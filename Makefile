test:
	DATABASE_DSN=mongodb://vectorako_svc_faqs:vectorako_svc_faqs@192.168.1.200:30017/vectorako_svc_faqs?authSource=vectorako_svc_faqs \
	DATABASE_NAME=vectorako_svc_faqs \
	DATABASE_COLLECTION=faqs \
	go test -v --count=1 ./...

proto:
	protoc \
	-I internal/infrastructure/proto \
	--go_out=internal/infrastructure/grpc \
	--go_opt=paths=source_relative \
	--go-grpc_out=internal/infrastructure/grpc \
	--go-grpc_opt=paths=source_relative \
	internal/infrastructure/proto/model.proto

start-http:
	DATABASE_DSN=mongodb://vectorako_svc_faqs:vectorako_svc_faqs@192.168.1.200:30017/vectorako_svc_faqs?authSource=vectorako_svc_faqs \
	DATABASE_NAME=vectorako_svc_faqs \
	DATABASE_COLLECTION=faqs \
	SERVER_ADDRESS=:3001 \
	OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4317 \
	go run cmd/http/main.go

start-grpc:
	DATABASE_DSN=mongodb://vectorako_svc_faqs:vectorako_svc_faqs@192.168.1.200:30017/vectorako_svc_faqs?authSource=vectorako_svc_faqs \
	DATABASE_NAME=vectorako_svc_faqs \
	DATABASE_COLLECTION=faqs \
	SERVER_ADDRESS=:3001  \
	OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4317 \
	go run cmd/grpc/main.go

local-forward-collector:
	kubectl -n observability port-forward svc/otel-collector 4317:4317
local-forward-loki:
	kubectl -n observability port-forward svc/loki 3100:3100
local-logs-collector:
	kubectl -n observability logs -l app=otel-collector -f
local-forward-grafana:
	kubectl -n observability port-forward svc/grafana 3001:3000
local-forward-prometheus:
	kubectl -n observability port-forward svc/prometheus 9090:9090