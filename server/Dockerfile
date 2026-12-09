FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /area .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /area /area
EXPOSE 8080
ENTRYPOINT ["/area"]
CMD ["serve"]
