FROM golang:1.25 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/redfish-server .

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/redfish-server /redfish-server
EXPOSE 8080
ENTRYPOINT ["/redfish-server"]
