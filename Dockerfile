FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
# Generate the Ent code first: go mod tidy fails while it is missing.
RUN go generate ./ent && go mod tidy && CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM alpine:3.22
RUN adduser -D -u 10001 app
USER app
COPY --from=build /out/server /usr/local/bin/server
EXPOSE 8080
ENTRYPOINT ["server"]
