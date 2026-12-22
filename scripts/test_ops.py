import subprocess
import unittest
from unittest.mock import patch

import ops


class EnsureTests(unittest.TestCase):
    def ensure(self, running):
        def compose(*args, **kwargs):
            if args[0] == 'config':
                return 'cli-proxy-api\ncpa-manager-plus\nhttps\n'
            if isinstance(running, Exception):
                raise running
            return running

        with patch.object(ops, 'compose', compose), patch.object(ops, 'main') as main:
            ops.ensure()
        return main

    def test_leaves_running_stack_alone_without_taking_the_lock(self):
        self.ensure('https\ncpa-manager-plus\ncli-proxy-api\n').assert_not_called()

    def test_starts_stack_that_is_not_fully_running(self):
        cases = {
            'docker missing': FileNotFoundError('docker'),
            'engine down': subprocess.CalledProcessError(1, 'docker'),
            'engine hung': subprocess.TimeoutExpired('docker', 30),
            'all stopped': '',
            'one service stopped': 'cli-proxy-api\ncpa-manager-plus\n',
        }
        for name, running in cases.items():
            with self.subTest(name):
                self.ensure(running).assert_called_once_with(ops.start)


if __name__ == '__main__':
    unittest.main()
