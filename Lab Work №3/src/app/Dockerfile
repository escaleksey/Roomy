FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY internal/ ./internal/
COPY cmd/ ./cmd/
RUN CGO_ENABLED=0 go build -trimpath -o /out/roomy ./cmd/roomy

FROM alpine:3.22
COPY --from=build /out/roomy /usr/local/bin/roomy
COPY --chmod=755 demo-booking.sh /usr/local/bin/demo-booking
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/roomy"]
