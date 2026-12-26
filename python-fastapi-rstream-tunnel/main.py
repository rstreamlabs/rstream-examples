# See LICENSE file in the project root for license information.

"""Serve a FastAPI application through a published rstream HTTP tunnel.

The application keeps its normal FastAPI shape. The rstream SDK provides the
network surface: a published tunnel for standard HTTP clients, or a private
tunnel reachable only through an rstream dial. No local HTTP server, reverse
proxy, or open port is involved.
"""

from __future__ import annotations

import argparse
import asyncio
from contextlib import suppress

from fastapi import FastAPI

import rstream

app = FastAPI(title="python-fastapi-rstream-tunnel")


@app.get("/")
async def root() -> dict[str, str]:
    return {"service": "python-fastapi-rstream-tunnel", "status": "ok"}


@app.get("/items/{item_id}")
async def read_item(item_id: int) -> dict[str, int | str]:
    return {"item_id": item_id, "source": "rstream tunnel"}


@app.get("/healthz")
async def healthz() -> dict[str, str]:
    return {"status": "healthy"}


async def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--name", default="python-fastapi-demo", help="tunnel name")
    parser.add_argument(
        "--private",
        action="store_true",
        help="create an unpublished tunnel reachable only through an rstream dial",
    )
    parser.add_argument(
        "--token-auth",
        action="store_true",
        help="require an rstream token at the edge of the published endpoint",
    )
    parser.add_argument("--guest-email", action="append", help="allow a visitor by email code (repeatable)")
    args = parser.parse_args()
    auth = rstream.TunnelAuth(token=True) if args.token_auth else None
    if args.guest_email is not None:
        if args.private:
            parser.error("--guest-email requires a published HTTP endpoint")
        if not hasattr(rstream, "GuestAccess"):
            parser.error("install an rstream SDK with guest access support")
        guest = rstream.GuestAccess(emails=tuple(args.guest_email))
        auth = rstream.TunnelAuth(guest=guest, token=args.token_auth)
    if args.private and args.token_auth:
        parser.error("--token-auth applies to published endpoints only")
    async with (
        app.router.lifespan_context(app),
        rstream.Client.from_env() as client,
        await client.connect() as control,
    ):
        if args.private:
            # The private path carries opaque HTTP/1.1 bytes and needs no
            # public protocol or edge authentication declaration.
            tunnel = await control.create_tunnel(
                name=args.name,
                publish=False,
                labels={"app": "python-fastapi-demo"},
            )
            print(f"Private tunnel ready: rstrm://{args.name}", flush=True)
        else:
            tunnel = await control.create_tunnel(
                name=args.name,
                protocol="http",
                http_version="http/1.1",
                publish=True,
                auth=auth,
                labels={"app": "python-fastapi-demo"},
            )
            print("Forwarding address:", tunnel.forwarding_address, flush=True)
        await rstream.asgi.serve(app, tunnel)


if __name__ == "__main__":
    with suppress(KeyboardInterrupt):
        asyncio.run(main())
