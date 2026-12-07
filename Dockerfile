FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY internal/ internal/
COPY cmd/ cmd/
RUN CGO_ENABLED=0 go build -trimpath -o /out/ ./cmd/...

FROM scratch
ARG SERVICE
COPY --from=builder /out/${SERVICE} /service
ENTRYPOINT ["/service"]
