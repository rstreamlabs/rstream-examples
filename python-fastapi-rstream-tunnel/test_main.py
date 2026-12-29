from contextlib import asynccontextmanager
import asyncio
import unittest
from types import SimpleNamespace
from unittest.mock import AsyncMock, MagicMock, patch

from fastapi import FastAPI
import dial_client
import main
import rstream


class PrivateClientTest(unittest.IsolatedAsyncioTestCase):
    async def test_empty_stream_is_not_a_successful_http_exchange(self):
        stream = MagicMock()
        stream.drain = AsyncMock()
        stream.read = AsyncMock(return_value=b"")
        stream.__aenter__.return_value = stream
        client = MagicMock()
        client.__aenter__.return_value = client
        client.dial = AsyncMock(return_value=stream)
        with (
            patch.object(rstream.Client, "from_env", return_value=client),
            patch("sys.argv", ["dial_client.py", "--name", "reports"]),
            self.assertRaisesRegex(SystemExit, "No HTTP response"),
        ):
            await dial_client.main()
        client.dial.assert_awaited_once_with("reports")


class ApplicationLifecycleTest(unittest.IsolatedAsyncioTestCase):
    async def test_application_owns_startup_and_shutdown_on_all_exit_paths(self):
        for failure in ("none", "connect", "serve", "cancel"):
            with self.subTest(failure=failure):
                await self.check_exit_path(failure)

    async def test_guests_never_fall_back_to_public_access(self):
        with patch.object(rstream.Client, "from_env") as connect:
            with patch("sys.argv", ["main.py", "--private", "--guest-email", "a@example.org"]):
                with self.assertRaises(SystemExit):
                    await main.main()
            with patch("sys.argv", ["main.py", "--guest-email", "a@example.org"]):
                with patch.object(main, "rstream", SimpleNamespace(Client=rstream.Client)):
                    with self.assertRaises(SystemExit):
                        await main.main()
            connect.assert_not_called()

    async def test_published_tunnel_uses_the_invited_email(self):
        await self.check_exit_path("none", guest=True)

    async def check_exit_path(self, failure, guest=False):
        events = []

        @asynccontextmanager
        async def lifespan(app):
            app.state.ready = True
            events.append("startup")
            try:
                yield
            finally:
                app.state.ready = False
                events.append("shutdown")

        app = FastAPI(lifespan=lifespan)
        control = MagicMock()
        control.__aenter__ = AsyncMock(return_value=control)
        control.__aexit__ = AsyncMock(return_value=False)
        tunnel = MagicMock(forwarding_address="https://example.test")
        control.create_tunnel = AsyncMock(return_value=tunnel)
        client = MagicMock()
        client.__aenter__ = AsyncMock(return_value=client)
        client.__aexit__ = AsyncMock(return_value=False)

        async def connect():
            self.assertTrue(app.state.ready)
            events.append("connect")
            if failure == "connect":
                raise RuntimeError("synthetic connect failure")
            return control

        async def serve(application, accepted):
            self.assertIs(application, app)
            self.assertIs(accepted, tunnel)
            self.assertTrue(app.state.ready)
            events.append("serve")
            if failure == "serve":
                raise RuntimeError("synthetic serving failure")
            if failure == "cancel":
                raise asyncio.CancelledError

        client.connect = connect
        with (
            patch.object(main, "app", app),
            patch.object(rstream.Client, "from_env", return_value=client),
            patch.object(rstream.asgi, "serve", side_effect=serve),
            patch("sys.argv", ["main.py", "--guest-email", "a@example.org"] if guest else ["main.py"]),
        ):
            if failure == "none":
                await main.main()
            else:
                expected = asyncio.CancelledError if failure == "cancel" else RuntimeError
                with self.assertRaises(expected):
                    await main.main()
        if guest:
            auth = control.create_tunnel.call_args.kwargs["auth"]
            self.assertEqual(auth.guest.emails, ("a@example.org",))
            self.assertFalse(auth.token)
        self.assertEqual(events, ["startup", "connect"] + ([] if failure == "connect" else ["serve"]) + ["shutdown"])
        self.assertFalse(app.state.ready)
        client.__aexit__.assert_awaited_once()


if __name__ == "__main__":
    unittest.main()
