FROM postgres:18-alpine

RUN apk add --no-cache openssl
COPY --chmod=755 qualification/start-postgres.sh /usr/local/bin/start-postgres.sh

ENTRYPOINT ["/usr/local/bin/start-postgres.sh"]
