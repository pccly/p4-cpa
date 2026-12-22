import subprocess
import unittest
from unittest.mock import patch

import ops

PS = ('ps', '--status', 'running', '--status', 'restarting', '--services')


class EnsureTests(unittest.TestCase):
    def ensure(self, present, config='cli-proxy-api\ncpa-manager-plus\nhttps\n'):
        def compose(*args, **kwargs):
            self.assertGreater(kwargs['timeout'], 0)
            result = {('config', '--services'): config, PS: present}[args]
            if isinstance(result, Exception):
                raise result
            return result

        with patch.object(ops, 'compose', compose), patch.object(ops, 'main') as main:
            try:
                ops.ensure()
            finally:
                self.main = main

    def test_leaves_running_stack_alone_without_taking_the_lock(self):
        self.ensure('https\ncpa-manager-plus\ncli-proxy-api\n')
        self.main.assert_not_called()

    def test_recovers_stack_that_is_not_fully_running(self):
        cases = {
            'engine down': subprocess.CalledProcessError(1, 'docker'),
            'engine hung': subprocess.TimeoutExpired('docker', 30),
            'all stopped': '',
            'one service stopped': 'cli-proxy-api\ncpa-manager-plus\n',
        }
        for name, present in cases.items():
            with self.subTest(name):
                self.ensure(present)
                self.main.assert_called_once_with(ops.recover)

    def test_reports_broken_configuration_without_taking_the_lock(self):
        for error in (FileNotFoundError('docker'), subprocess.CalledProcessError(1, 'docker')):
            with self.subTest(type(error).__name__), self.assertRaisesRegex(SystemExit, 'Operation failed'):
                self.ensure('', config=error)
            self.main.assert_not_called()

    def test_recovery_keeps_existing_containers_and_is_time_limited(self):
        with patch.object(ops, 'run'), patch.object(ops, 'compose') as compose:
            ops.recover()
        self.assertIn('--no-recreate', compose.call_args.args)
        self.assertGreater(compose.call_args.kwargs['timeout'], 240)


if __name__ == '__main__':
    unittest.main()
