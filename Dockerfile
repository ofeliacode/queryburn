FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/queryburn ./cmd/queryburn

FROM alpine:3.20
RUN adduser -D -H -u 10001 queryburn
USER queryburn
WORKDIR /app
COPY --from=build /out/queryburn /usr/local/bin/queryburn
COPY examples ./examples
ENTRYPOINT ["queryburn"]
CMD ["watch"]
