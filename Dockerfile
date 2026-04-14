FROM golang:1.26.2 AS build

WORKDIR /app

COPY go.mod *.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o ./api ./cmd/api/main.go

FROM gcr.io/distroless/base-debian12:nonroot

WORKDIR /

EXPOSE 3000 

COPY --from=build /app/api . 

USER nonroot:nonroot

ENTRYPOINT [ "./api" ]
