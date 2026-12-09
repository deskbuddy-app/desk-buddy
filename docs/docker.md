# Running Desk Buddy's server in Docker

Desk Buddy's server is a JavaScript app that runs on Bun. On a Mac it is
bundled inside Desk Buddy.app; on a home server you can run it in a
container instead. This is useful if you want the server to stay up while
your main computer sleeps and wouldn't like to setup a Cloudflare account.

The container runs the same server the Mac app runs (`worker/local/server.js`).
The Kindle, the phone page and the Windows app connect to it the same way.

## What you need

- Docker, with the Compose plugin (`docker compose version` should work).
- A key. This is a long random string that the Kindle and the phone page
  use to prove they are allowed in. It is not a password you type often;
  pick something long and keep it somewhere safe.

## Run it

From the root of this repository:

```sh
cp .env.example .env
```

In `.env`, set `DESK_BUDDY_KEY` to a long random key (`openssl rand -hex 32` makes one)
and `TZ` to your time zone (like `America/New_York`), so the calendar and clock are right.
Then:

```sh
docker compose up -d --build
```

The server is now listening on port 8787. Its data lives in ./data
next to the compose file, so it survives restarts and rebuilds.

To watch it:
```sh
docker compose logs -f
```

To stop it:
```sh
docker compose down
```

## Connect the Kindle

The Kindle reads a config.json from the desk folder you copied onto it.
Point it at the server and give it the same key:
```json
{
  "server": "http://<your-server-ip>:8787",
  "key": "<your DESK_BUDDY_KEY>"
}
```

Replace `<your-server-ip>` with the address of the machine running the
container, and the key with the one you generated above. Open Desk Buddy on
the Kindle afterwards.

The Kindle can't find a server in Docker by itself, so this step is needed.
The Kindle must be on the same network as the server, or able to reach it. A Paperwhite 2 can only join 2.4 GHz, WPA2 networks.

## Connect from a browser (the phone page)

Open this link once on the device you want to use:

```
http://<your-server-ip>:8787/?key=<your DESK_BUDDY_KEY>
```

The server remembers the device after that, so the key is only needed the
first time. This works from any modern browser, including on a computer.

## About the Windows app

The Windows app's server setting expects a Cloudflare Worker URL and will
not accept a plain address like the one above. Until that changes, use the
phone page in a browser on Windows instead.

## Data and backups

Everything the server keeps (tasks, settings, calendar links, weather) lives
in ./data. Copy that folder to back it up. It is a normal SQLite database
and small JSON files, so you can inspect it if you need to.

### Updating

Rebuild the image to pick up a new version:

```sh
git pull
docker compose up -d --build
```

Your data is untouched.