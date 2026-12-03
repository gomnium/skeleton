FROM debian:bookworm-slim AS sources
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /src/skeleton
COPY internal/scripts/checkout-dependencies.sh internal/scripts/
COPY internal/tooling/framework-revision.env internal/tooling/
ARG FRAMEWORK_COMMIT
RUN bash internal/scripts/checkout-dependencies.sh --image

FROM golang:1.27.4-bookworm AS backend
WORKDIR /src/skeleton
COPY --from=sources /src/gomnium /src/gomnium
COPY --from=sources /src/skeleton/extensions ./extensions
COPY . .
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/gomnium-skeleton . && \
    CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/healthcheck ./internal/tooling/healthcheck
RUN go run ./internal/tooling/publishlocale

FROM node:24-bookworm AS frontend
WORKDIR /src/vue
COPY --from=sources /src/vue ./
RUN npm ci && npm run build:lib
WORKDIR /src/skeleton/frontend
COPY --from=sources /src/skeleton/extensions/administration/frontend /src/skeleton/extensions/administration/frontend
COPY --from=sources /src/gomnium/locale/client /src/gomnium/locale/client
COPY frontend ./
COPY public ../public
COPY --from=backend /src/skeleton/public/assets/locales ../public/assets/locales
RUN npm ci --install-links=false && npm run build && mkdir /locale-live

FROM frontend AS browser-tests
COPY tests/testdata ../tests/testdata
RUN npm test && npx playwright install --with-deps chromium && npm run test:browser

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=backend /out/ ./
COPY config.json ./
COPY --from=frontend /src/skeleton/public ./public
COPY --from=frontend --chown=65532:65532 /locale-live /app/public/assets/locales/live
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/gomnium-skeleton"]
CMD ["serve"]
