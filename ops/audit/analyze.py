#!/usr/bin/env python3
"""将 execve TSV 审计日志按容器、用户聚合，并标记可疑的高速连续命令。"""
import argparse
import csv
from collections import defaultdict
from pathlib import Path


def read_csv(path):
    with open(path, newline='', encoding='utf-8') as f:
        return list(csv.DictReader(f, delimiter='\t'))


def load_mapping(path, cgroup_path=None):
    by_cgroup, by_id, by_name = {}, {}, {}
    for row in read_csv(path):
        name = row.get('docker_name', '')
        if name:
            by_name[name] = row
        did = row.get('docker_id', '')
        if did:
            by_id[did] = row
        cg = row.get('cgroup_id', '')
        if cg:
            by_cgroup[cg] = row
    if cgroup_path:
        for row in read_csv(cgroup_path):
            cg = row.get('cgroup_id', '')
            if cg:
                by_cgroup[cg] = row
    return by_cgroup, by_id, by_name


def owner_for(key, by_cgroup, by_id, by_name):
    return by_cgroup.get(key) or by_id.get(key) or by_name.get(key)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('log', type=Path)
    parser.add_argument('--mapping', required=True, type=Path)
    parser.add_argument('--cgroup-mapping', type=Path,
                        help='可选：export-mapping.sh 生成的 *.cgroup.csv')
    parser.add_argument('--threshold', type=int, default=3, help='连续命令间隔秒数，默认 3')
    args = parser.parse_args()
    by_cgroup, by_id, by_name = load_mapping(args.mapping, args.cgroup_mapping)
    events = defaultdict(list)
    for line in args.log.read_text(errors='replace').splitlines():
        parts = line.split('\t')
        if len(parts) < 5 or not parts[0].isdigit():
            continue
        timestamp, pid, key, exe, argv = parts[:5]
        owner = owner_for(key, by_cgroup, by_id, by_name) or {}
        name = owner.get('docker_name', 'unknown')
        username = owner.get('username', 'unknown')
        events[(username, name)].append((int(timestamp), pid, exe, argv))

    for (username, name), rows in sorted(events.items()):
        rows.sort()
        rapid = sum(1 for prev, cur in zip(rows, rows[1:]) if cur[0] - prev[0] < args.threshold * 1000)
        editors = sum(1 for row in rows if Path(row[2]).name in {'vim', 'vi', 'nano', 'emacs'})
        print(f'user={username}\tcontainer={name}\tcommands={len(rows)}\trapid={rapid}\teditors={editors}')
        if rapid >= 5 and editors == 0:
            print(f'  FLAG: 连续 {rapid} 条命令间隔小于 {args.threshold}s 且没有交互编辑行为')


if __name__ == '__main__':
    main()