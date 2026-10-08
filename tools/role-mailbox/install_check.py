"""Install one project check in the current user's existing cron service."""
import argparse
import os
from pathlib import Path
import shlex
import subprocess

from mailbox import project_root


def cron_line(db):
    # cron has a small environment; preserve this user's runtime locations explicitly.
    command = shlex.join(['env', 'PATH=' + os.environ['PATH'], 'HOME=' + os.environ['HOME'],
                         'CODEX_HOME=' + os.environ.get('CODEX_HOME', str(Path.home() / '.codex')),
                         str(project_root() / 'tools/role-mailbox/role-mailbox'),
                         '--db', str(db), 'check', '--quiet'])
    return '*/10 * * * * ' + command.replace('%', r'\%') + ' >> ' + shlex.quote(str(db.parent / 'check.log')) + ' 2>&1 # xui-role-mailbox-check ' + str(db)


def install(db):
    previous = subprocess.run(['crontab', '-l'], text=True, capture_output=True)
    if previous.returncode and 'no crontab for' not in previous.stderr:
        raise RuntimeError(previous.stderr.strip())
    marker = '# xui-role-mailbox-check ' + str(db)
    lines = [line for line in previous.stdout.splitlines() if not line.endswith(marker)]
    lines.append(cron_line(db))
    subprocess.run(['crontab', '-'], input='\n'.join(lines) + '\n', text=True, check=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--db', type=Path, required=True)
    args = parser.parse_args()
    install(args.db.resolve())
