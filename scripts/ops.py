#!/usr/bin/env python3
"""Serialized host operations for this checkout's Compose project."""
import datetime
import fcntl
import io
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import sys
import tarfile
import uuid

ROOT = Path(__file__).resolve().parent.parent
os.chdir(ROOT)
os.umask(0o077)


def run(*args, capture=False, timeout=None):
    return subprocess.run(args, check=True, text=True,
                          stdout=subprocess.PIPE if capture else None,
                          timeout=timeout).stdout


def compose(*args, **kwargs):
    return run('docker', 'compose', *args, **kwargs)


# Front-end services keep serving during a backup; only services that own the
# SQLite database and credential files are stopped for a consistent copy.
BACKUP_STOP_EXEMPT = {'https'}


def snapshot(paths, staging):
    """Copy paths into staging. APFS clones are instant, so the stop window stays short."""
    for name in paths:
        source, target = ROOT / name, staging / name
        if sys.platform == 'darwin':
            try:
                subprocess.run(['cp', '-c', '-R', '-p', str(source), str(target)], check=True,
                               stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                continue
            except subprocess.CalledProcessError:
                if target.is_dir():
                    shutil.rmtree(target)
                elif target.exists():
                    target.unlink()
        if source.is_dir():
            shutil.copytree(source, target, symlinks=True)
        else:
            shutil.copy2(source, target)


def backup(on_created=None):
    destination = Path(os.environ.get('BACKUP_DIR', str(Path.home() / 'Backups/p4-cpa'))).expanduser().resolve()
    if destination == ROOT or ROOT in destination.parents:
        raise ValueError('BACKUP_DIR must be outside the repository.')
    keep = int(os.environ.get('BACKUP_KEEP', '14'))
    if keep < 0:
        raise ValueError('BACKUP_KEEP must be nonnegative; 0 retains all archives.')
    paths = ['.env', 'config.yaml', 'auths', 'data', 'plugins']
    for name in paths:
        if not (ROOT / name).exists() or (ROOT / name).is_symlink():
            raise ValueError(f'{name} must exist locally and must not be a symlink.')
    if not (ROOT / 'data/data.key').is_file() or not (ROOT / 'data/usage.sqlite').is_file():
        raise ValueError('Start the stack once to create SQLite and data.key before backing up.')
    compose('config', '--quiet')
    revision = run('git', 'rev-parse', 'HEAD', capture=True).strip()
    running = compose('ps', '--status', 'running', '--services', capture=True).split()
    stopped = [service for service in running if service not in BACKUP_STOP_EXEMPT]
    destination.mkdir(parents=True, exist_ok=True, mode=0o700)
    # Backups are serialized by the operations lock, so leftover staging is from a killed run.
    for leftover in destination.glob('.p4-cpa-staging-*'):
        if leftover.is_dir() and not leftover.is_symlink():
            shutil.rmtree(leftover)
    stamp = datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%SZ')
    token = uuid.uuid4().hex[:8]
    archive = destination / f'p4-cpa-{stamp}-{token}.tar.gz'
    partial = archive.with_suffix('.partial')
    staging = destination / f'.p4-cpa-staging-{stamp}-{token}'
    restart_error = None
    try:
        staging.mkdir(mode=0o700)
        try:
            if stopped:
                compose('stop', '--timeout', '30', *stopped)
            # Docker stop has completed, so SQLite and auth files are now quiescent.
            snapshot(paths, staging)
        finally:
            # Restore every service that was running (a no-op for exempt ones still up),
            # including after a snapshot failure.
            if stopped:
                try:
                    compose('start', '--wait', '--wait-timeout', '120', *running)
                except Exception as error:  # Finish the archive first; the snapshot is complete.
                    restart_error = error
                    print(f'Restart after backup snapshot failed: {error}', file=sys.stderr, flush=True)
        # The services are back; compress the quiescent snapshot.
        with partial.open('xb') as output:
            os.chmod(partial, 0o600)
            with tarfile.open(fileobj=output, mode='w:gz') as tar:
                for name in paths:
                    tar.add(staging / name, arcname=name)
                metadata = json.dumps({'commit': revision, 'createdAt': stamp}).encode()
                info = tarfile.TarInfo('p4-cpa-backup.json')
                info.size, info.mode = len(metadata), 0o600
                tar.addfile(info, io.BytesIO(metadata))
        os.replace(partial, archive)
        if on_created:
            on_created(archive)
    finally:
        if staging.exists():
            shutil.rmtree(staging)
    if restart_error is not None:
        raise restart_error
    print(f'Backup: {archive}', flush=True)
    # Prune only this script's completed archives, after a successful backup/restart.
    pattern = re.compile(r'p4-cpa-\d{8}T\d{6}Z-[0-9a-f]{8}\.tar\.gz')
    archives = sorted((p for p in destination.iterdir()
                       if pattern.fullmatch(p.name) and p.is_file() and not p.is_symlink()),
                      key=lambda p: p.stat().st_mtime_ns, reverse=True)
    for old in archives[keep:] if keep else []:
        old.unlink()
        print(f'Pruned: {old.name}', flush=True)
    return archive


def upgrade():
    if run('git', 'status', '--porcelain', capture=True).strip():
        raise ValueError('Commit or stash changes before upgrading.')
    previous = run('git', 'rev-parse', 'HEAD', capture=True).strip()
    archive = backup()
    print(f'Previous commit: {previous}', flush=True)
    try:
        run('git', 'pull', '--ff-only', 'origin', 'main')
        compose('build')
        compose('up', '-d', '--wait', '--wait-timeout', '120')
        run(str(ROOT / 'scripts/verify.sh'))
    except BaseException:
        print(f'Upgrade failed. Previous commit: {previous}; backup: {archive}.\n'
              'See docs/hosting.md for manual rollback. No automatic data restore was attempted.',
              file=sys.stderr)
        raise


def start(*options):
    runtime = os.environ.get('P4_CPA_RUNTIME', 'orbstack')
    if runtime == 'orbstack':
        run('orb', 'start', timeout=120)
    elif runtime == 'colima':
        run('colima', 'start', timeout=180)
    elif runtime != 'existing':
        raise ValueError('P4_CPA_RUNTIME must be orbstack, colima, or existing.')
    run('docker', 'info', timeout=30, capture=True)
    compose('up', '-d', '--no-build', *options, '--wait', '--wait-timeout', '120', timeout=400)


def recover():
    start('--no-recreate')


def ensure():
    try:
        expected = compose('config', '--services', capture=True, timeout=30).split()
    except (OSError, subprocess.SubprocessError) as error:
        sys.exit(f'Operation failed: {error}')
    try:
        present = compose('ps', '--status', 'running', '--status', 'restarting', '--services',
                          capture=True, timeout=30).split()
    except subprocess.SubprocessError:
        present = []
    if set(expected) <= set(present):
        return
    print(f'{datetime.datetime.now().isoformat(timespec="seconds")} Stack is not running; starting it.', flush=True)
    main(recover)


def interrupted(_signum, _frame):
    raise KeyboardInterrupt


def main(operation):
    try:
        signal.signal(signal.SIGTERM, interrupted)
        (ROOT / '.artifacts').mkdir(exist_ok=True)
        with (ROOT / '.artifacts/operations.lock').open('a') as lock:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            operation()
    except BlockingIOError:
        sys.exit('Another p4-cpa operation is running in this checkout.')
    except (ValueError, OSError, subprocess.SubprocessError, KeyboardInterrupt) as error:
        sys.exit(f'Operation failed: {error}')


if __name__ == '__main__':
    if len(sys.argv) != 2 or sys.argv[1] not in ('backup', 'upgrade', 'start', 'ensure'):
        sys.exit('Usage: ops.py backup|upgrade|start|ensure')
    if sys.argv[1] == 'ensure':
        ensure()
        sys.exit()
    main({'backup': backup, 'upgrade': upgrade, 'start': start}[sys.argv[1]])
