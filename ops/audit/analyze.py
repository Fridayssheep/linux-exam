#!/usr/bin/env python3
"""将 execve TSV 审计日志按容器、用户聚合，并标记可疑的高速连续命令。"""
import argparse
import csv
from collections import defaultdict
from pathlib import Path


def read_mapping(path):
    with open(path, newline='', encoding='utf-8') as f:
        rows = list(csv.DictReader(f, delimiter='\t'))
    if not rows:
        return {}, {}
    by_id = {r.get('docker_id', ''): r for r in rows if r.get('docker_id')}
    by_name = {r.get('docker_name', ''): r for r in rows if r.get('docker_name')}
    return by_id, by_name


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('log', type=Path)
    parser.add_argument('--mapping', required=True, type=Path)
    parser.add_argument('--threshold', type=int, default=3, help='连续命令间隔秒数，默认 3')
    args = parser.parse_args()
    by_id, by_name = read_mapping(args.mapping)
    events = defaultdict(list)
    for line in args.log.read_text(errors='replace').splitlines():
        parts = line.split('\t')
        if len(parts) < 5 or not parts[0].isdigit():
            continue
        timestamp, pid, cgroup, exe, argv = parts[:5]
        owner = by_id.get(cgroup) or by_name.get(cgroup)
        key = (owner or {}).get('docker_name', 'unknown')
        username = (owner or {}).get('username', 'unknown')
        events[(username, key)].append((int(timestamp), pid, exe, argv))

    for (username, name), rows in sorted(events.items()):
        rows.sort()
        rapid = sum(1 for prev, cur in zip(rows, rows[1:]) if cur[0] - prev[0] < args.threshold * 1000)
        editors = sum(1 for row in rows if Path(row[2]).name in {'vim', 'vi', 'nano', 'emacs'})
        print(f'user={username}\tcontainer={name}\tcommands={len(rows)}\trapid={rapid}\teditors={editors}')
        if rapid >= 5 and editors == 0:
            print(f'  FLAG: 连续 {rapid} 条命令间隔小于 {args.threshold}s 且没有交互编辑行为')


if __name__ == '__main__':
    main()