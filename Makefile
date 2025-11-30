.PHONY: proto-gen

# Generate Protobuf files using Docker to avoid local dependency issues
proto-gen:
	docker run --rm -v $(PWD):/workspace -w /workspace rvolosatovs/protoc:4.0.0 \
		--proto_path=api/proto \
		--go_out=api/proto --go_opt=paths=source_relative \
		--go-grpc_out=api/proto --go-grpc_opt=paths=source_relative \
		api/proto/user/v1/user.proto \
		api/proto/product/v1/product.proto \
		api/proto/order/v1/order.proto

# Tidy all modules
tidy:
	cd api && go mod tidy
	cd pkg && go mod tidy
	cd services/user && go mod tidy
	cd services/product && go mod tidy
	cd services/order && go mod tidy

# Run all services
up:
	cd deploy && docker-compose up --build -d

# Stop all services
down:
	cd deploy && docker-compose down
