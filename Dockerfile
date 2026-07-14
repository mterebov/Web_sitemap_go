# --- сборка ---
FROM golang:1.25-alpine AS build

WORKDIR /src

# зависимости кэшируются отдельным слоем
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /bin/sitemap-generator .

# --- рантайм ---
FROM alpine:3.22

WORKDIR /app

COPY --from=build /bin/sitemap-generator /usr/local/bin/sitemap-generator
# статика отдаётся из ./web относительно рабочей директории
COPY web ./web

EXPOSE 8870

CMD ["sitemap-generator"]
