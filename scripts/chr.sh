#!/usr/bin/env bash
# Disposable CHR, with four data interfaces and a separate management NIC.
set -euo pipefail
workdir="${CHR_WORKDIR:?Set CHR_WORKDIR to a disposable directory}"
mkdir -p "$workdir"
case "${1:-}" in
  start)
    version="${2:?Usage: chr.sh start VERSION}"
    [[ "$version" =~ ^7\.[0-9]+\.[0-9]+$ ]] || { echo 'Expected a RouterOS 7 patch release' >&2; exit 1; }
    if [[ -f "$workdir/qemu.pid" ]] && kill -0 "$(cat "$workdir/qemu.pid")" 2>/dev/null; then
      echo 'CHR is already running in this directory' >&2
      exit 1
    fi
    cache="${CHR_CACHE_DIR:-$PWD/.cache/chr}"
    mkdir -p "$cache"
    image="$cache/chr-$version.img"
    if [[ ! -s "$image" ]]; then
      curl -fL --retry 5 --retry-all-errors --retry-delay 5 \
        "https://download.mikrotik.com/routeros/$version/chr-$version.img.zip" -o "$workdir/chr.zip"
      unzip -p "$workdir/chr.zip" "chr-$version.img" > "$image.tmp"
      [[ -s "$image.tmp" ]]
      mv "$image.tmp" "$image"
      rm "$workdir/chr.zip"
    fi
    # Bootstrap arrives on ether1. tools/testenv gives ether5 a static address
    # before the suite can disable or bridge any of ether1 through ether4.
    # QEMU's user networking never bridges this guest onto the host network.
    qemu-system-x86_64 -enable-kvm -m 512 -smp 2 \
      -drive "file=$image,format=raw,snapshot=on" \
      -netdev user,id=data1,hostfwd=tcp:127.0.0.1:18727-:8728 \
      -device e1000,netdev=data1,mac=52:54:00:12:34:01 \
      -netdev user,id=data2,net=10.0.4.0/24,restrict=on \
      -device e1000,netdev=data2,mac=52:54:00:12:34:02 \
      -netdev user,id=data3,net=10.0.5.0/24,restrict=on \
      -device e1000,netdev=data3,mac=52:54:00:12:34:03 \
      -netdev user,id=data4,net=10.0.6.0/24,restrict=on \
      -device e1000,netdev=data4,mac=52:54:00:12:34:04 \
      -netdev user,id=management,net=10.0.3.0/24,hostfwd=tcp:127.0.0.1:18728-:8728,hostfwd=tcp:127.0.0.1:18729-:8729,hostfwd=tcp:127.0.0.1:18443-:443 \
      -device e1000,netdev=management,mac=52:54:00:12:34:05 \
      -display none -serial "file:$workdir/serial.log" \
      -daemonize -pidfile "$workdir/qemu.pid"
    ;;
  stop)
    if [[ -f "$workdir/qemu.pid" ]]; then
      kill "$(cat "$workdir/qemu.pid")" 2>/dev/null || true
      rm "$workdir/qemu.pid"
    fi
    ;;
  *) echo 'Usage: chr.sh start VERSION | stop' >&2; exit 1 ;;
esac
