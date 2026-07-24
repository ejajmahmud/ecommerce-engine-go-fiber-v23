# Production Container Definition for ecommerce-engine-go-fiber-v23
FROM alpine:3.19
RUN apk add --no-cache bash curl
WORKDIR /app
COPY . /app
CMD ["echo", "ecommerce-engine-go-fiber-v23 container active"]
