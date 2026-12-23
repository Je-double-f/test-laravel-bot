FROM golang:1.26-alpine AS source
WORKDIR /src
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/

FROM source AS tests
RUN go vet ./... && go test -count=1 -v ./...

FROM source AS build
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /bin/monitor-bot ./cmd/bot

FROM alpine:3.23
RUN apk add --no-cache ca-certificates
COPY --from=build /bin/monitor-bot /usr/local/bin/monitor-bot
USER 65532:65532
CMD ["/usr/local/bin/monitor-bot"]
