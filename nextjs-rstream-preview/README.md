# Preview a Next.js application and receive a webhook

Run the App Router app on loopback, then open a tunnel from its Node
process. The webhook inbox verifies signed requests and shows deliveries
on the home page.

## Start on loopback

Use Node.js 24 and npm. From the root of the examples checkout, install the preview application's dependencies.

```sh
cd nextjs-rstream-preview
npm ci
```

Start the preview from the same terminal.

```sh
npm run dev
```

Open `http://127.0.0.1:3000`. Expect the preview and webhook inbox.
Stop the development server with Ctrl+C. To verify signed delivery without
starting the app manually, run `npm run smoke:local`. It starts a loopback
fixture, checks the inbox and stops the fixture.

## Serve the application through rstream

Use a self-hosted Node process and a project that permits published HTTP.
Install the [rstream CLI](https://rstream.io/docs/getting-started/installation),
then sign in if needed. Use disposable content
in this preview, since its inbox displays delivery details. Set project
access controls before exposing sensitive data.

```sh
rstream login
```

List your projects to find the endpoint for the preview.

```sh
rstream project list
```

Replace `my-project-endpoint` with the endpoint for your preview project.

```sh
rstream project use my-project-endpoint
```

Generate a signing secret and copy the printed value for the GitHub webhook.

```sh
export GITHUB_WEBHOOK_SECRET="$(node -p 'require("node:crypto").randomBytes(24).toString("hex")')"
printf '%s\n' "$GITHUB_WEBHOOK_SECRET"
```

Start the preview in the same shell.

```sh
npm run dev:tunnel
```

Open the `Public URL`
printed by the server. Configure a GitHub webhook at `/api/webhooks/github`
on that origin. Choose `application/json` and enter the signing secret. Expect a signed delivery to appear in the inbox.
For a GitHub delivery, use a disposable preview whose edge policy allows the
callback. If the project requires an additional caller credential, use the
local smoke test or a relay that can present that credential.

The SDK passes requests and upgrades to Next.js and supervises the tunnel
using bounded retry. Ctrl+C stops the running server. Remove the temporary GitHub webhook after
testing. For an application
that keeps its existing HTTP listener, use [CLI forwarding](https://rstream.io/guides/expose-a-local-nextjs-app-with-rstream#add-a-cli-tunnel-sidecar-to-an-existing-app).

## Invite a reviewer

Use a Pro or Enterprise project in the [guest access pilot](https://rstream.io/docs/tunnels/http-tunnels/authentication)
that allows published HTTP tunnels. Stop the previous preview with Ctrl+C.
Leave `RSTREAM_TUNNEL_RSTREAM_AUTH` unset and replace the example address
with the reviewer's email address.

```sh
RSTREAM_TUNNEL_GUEST_EMAIL=reviewer@example.org npm run dev:tunnel
```

Open the printed `Public URL` in a private browser window. Enter the invited
address, then enter the code from the email in the same window. Expect the
preview and webhook inbox. Use disposable content and run webhook delivery
separately. GitHub cannot complete the email prompt.

To invite someone else, stop the preview with Ctrl+C and restart it with
the new address.

## Choose stable access

Use `RSTREAM_TUNNEL_HOSTNAME` for a hostname already assigned to the
project. Include that hostname in `NEXT_ALLOWED_DEV_ORIGINS` when
browsers need Next.js development assets through it. For a self-hosted
production process, run `npm run build` and then `npm run start:tunnel`
with the same configuration.

| Variable                                                                 | Purpose                                                                                 |
| ------------------------------------------------------------------------ | --------------------------------------------------------------------------------------- |
| `RSTREAM_CONFIG`, `RSTREAM_CONTEXT`                                      | Select the runtime's CLI-compatible configuration.                                      |
| `RSTREAM_TUNNEL_NAME`                                                    | Tunnel name. Defaults to `nextjs-preview`.                                              |
| `RSTREAM_TUNNEL_HOSTNAME`                                                | Request a stable hostname configured for the project.                                   |
| `RSTREAM_TUNNEL_LABELS`                                                  | Comma-separated `key=value` labels.                                                     |
| `RSTREAM_TUNNEL_GUEST_EMAIL`                                             | One email recipient. Incompatible with rstream auth. Token auth allows a separate path. |
| `RSTREAM_TUNNEL_TOKEN_AUTH`, `RSTREAM_TUNNEL_RSTREAM_AUTH`               | Request the corresponding caller authentication policy using `1`, `true` or `yes`.      |
| `RSTREAM_TUNNEL_RECONNECT_INITIAL_MS`, `RSTREAM_TUNNEL_RECONNECT_MAX_MS` | Initial and maximum retry delay. Defaults to 1000 and 30000 ms.                         |
| `PORT`                                                                   | Next.js server port setting. Defaults to 3000.                                          |
| `NEXT_ALLOWED_DEV_ORIGINS`                                               | Comma-separated hostnames allowed to request Next.js development assets.                |
| `GITHUB_WEBHOOK_SECRET`                                                  | Shared signing secret used by the webhook receiver.                                     |
| `WEBHOOK_DATA_DIR`                                                       | Directory where the sample stores webhook deliveries. Defaults to `.data`.              |

`npm run verify` runs the type check, local webhook smoke test, production
build and dependency audit.
