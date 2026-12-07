FROM oven/bun:1 AS base
WORKDIR /app

COPY . .

# handle cache
COPY package.json bun.lockb* ./

# install deps
RUN bun install --production

# Data directory for the SQLite DB and settings
RUN mkdir -p /data
VOLUME ["/data"]

# The server listens on this port; override with --port if needed
EXPOSE 8787

# Pass --data /data so the DB persists across container restarts
CMD ["sh", "-c", "bun local/server.js --data /data --key \"$DESK_BUDDY_KEY\" --port 8787"]