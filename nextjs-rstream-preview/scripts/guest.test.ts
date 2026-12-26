import assert from "node:assert/strict";
import test from "node:test";
import { guestOptions, loadServerConfig } from "../src/server/env";

test("guest previews require a supported email method", () => {
  const email = "a@example.org";
  assert.deepEqual(guestOptions(undefined, undefined), {});
  for (const info of [undefined, {}, { guestMethods: ["password"] }]) {
    assert.throws(() => guestOptions(email, info));
  }
  assert.deepEqual(guestOptions(email, { guestMethods: ["email"] }), {
    auth: { rstream: false, guest: { emails: [email] } },
  });
  delete process.env.VERCEL;
  process.env.RSTREAM_TUNNEL_GUEST_EMAIL = "";
  assert.throws(loadServerConfig);
  process.env.RSTREAM_TUNNEL_GUEST_EMAIL = email;
  process.env.RSTREAM_TUNNEL_RSTREAM_AUTH = "true";
  assert.throws(loadServerConfig);
});
