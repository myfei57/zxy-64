FROM golang:1.23

ENV GOPROXY=off
ENV GOSUMDB=off
ENV CGO_ENABLED=0

WORKDIR /src

COPY . .

RUN go build -mod=vendor -o /batterystore ./cmd/batterystore

CMD ["/batterystore", "-addr", ":8080", "-web-dir", "/src/web", "-data-dir", "/src/data"]
