"""Reachability probe for a broker wire whose address is not in the app.

The AKD build keeps its feed address in shared preferences that login fills
in (`AKD_FeedServerIP`, `AKDSL_FeedServerPort` in the dex), so the APK names
no host:port literal and the recorder has nothing to dial until the address
is known. This script answers three questions per row and nothing else:

  * does the name resolve, and to which addresses;
  * does the port accept a TCP connection;
  * if it does, what does the server say before it is asked anything.

Read-only by construction: it resolves a name, opens a connection, reads
whatever arrives unbidden, and closes it. It never writes a byte, so it
cannot log in, subscribe, or place an order, on any port it touches.
"""

from __future__ import annotations

import argparse
import errno
import socket
import sys

BANNER_WAIT = 2.0


def resolve(host: str) -> list[str]:
    try:
        infos = socket.getaddrinfo(host, None)
    except socket.gaierror as exc:
        print(f"{host} does-not-resolve ({exc.strerror or exc})")
        return []
    addrs = sorted({info[4][0] for info in infos})
    print(f"{host} resolves to {', '.join(addrs)}")
    return addrs


def probe(host: str, port: int, timeout: float) -> None:
    try:
        sock = socket.create_connection((host, port), timeout=timeout)
    except socket.gaierror as exc:
        print(f"{host}:{port} no-address ({exc.strerror or exc})")
        return
    except ConnectionRefusedError:
        print(f"{host}:{port} refused")
        return
    except socket.timeout:
        print(f"{host}:{port} timeout (no answer in {timeout:g}s)")
        return
    except OSError as exc:
        name = errno.errorcode.get(exc.errno or 0, str(exc.errno))
        print(f"{host}:{port} error {name} ({exc.strerror or exc})")
        return

    with sock:
        sock.settimeout(BANNER_WAIT)
        try:
            banner = sock.recv(256)
        except socket.timeout:
            print(f"{host}:{port} open, silent for {BANNER_WAIT:g}s")
            return
        except OSError as exc:
            print(f"{host}:{port} open, read failed ({exc.strerror or exc})")
            return
        if not banner:
            print(f"{host}:{port} open, closed by server before a banner")
            return
        print(f"{host}:{port} open, banner {banner!r}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument(
        "--host",
        action="append",
        default=[],
        help="a name, or several comma separated; may be repeated",
    )
    parser.add_argument(
        "--ports",
        default="8484",
        help="comma separated TCP ports to try on every host",
    )
    parser.add_argument("--timeout", type=float, default=4.0)
    args = parser.parse_args()

    hosts = [h.strip() for part in args.host for h in part.split(",") if h.strip()]
    ports = [int(p) for p in args.ports.split(",") if p.strip()]
    if not hosts:
        print("nothing to probe: pass --host", file=sys.stderr)
        return 2
    if not ports:
        print("nothing to probe: pass --ports", file=sys.stderr)
        return 2

    print(f"probing {len(hosts)} host(s) on {len(ports)} port(s), read-only")
    for host in hosts:
        if not resolve(host):
            continue
        for port in ports:
            probe(host, port, args.timeout)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
