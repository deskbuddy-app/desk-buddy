FROM oven/bun:1
WORKDIR /app

# dependencies first, so code changes don't reinstall them
COPY package.json package-lock.json ./
RUN bun install --production

COPY . .

# the SQLite database and settings live here
RUN mkdir -p /data
VOLUME ["/data"]
EXPOSE 8787

# the key comes from the KEY environment variable (kept off the command line),
# the time zone from TZ
CMD ["sh", "-c", "exec bun local/server.js --data /data --assets /app/public --port 8787 --tz \"${TZ:-Europe/London}\""]
