BINARY_NAME=myapp
CODE_DIR=./careerhub/posting_service/skillscanner

include test.env

## build: Build binary
build:
	@echo "Building..."
	@go build -ldflags="-s -w" -o ${BINARY_NAME} ${CODE_DIR}
	@echo "Built!"

## run: builds and runs the application
run: build
	@echo "Starting..."
	@env GRPC_ENDPOINT=${GRPC_ENDPOINT} ./${BINARY_NAME} 
	@echo "Started!"

## clean: runs go clean and deletes binaries
clean:
	@echo "Cleaning..."
	@go clean
	@rm ${BINARY_NAME}
	@echo "Cleaned!"

## start: an alias to run
start: run

## stop: stops the running application
stop:
	@echo "Stopping..."
	@-pkill -SIGTERM -f "./${BINARY_NAME}"
	@echo "Stopped!"

## restart: stops and starts the application
restart: stop start

# proto 타겟은 없다 — gRPC 계약의 원천은 provider 저장소이고(ADR-0020), 이 저장소는
# 생성물을 공표 좌표(go.mod의 api/scanner 태그 핀)로 결합한다. 여기서 재생성하지 않는다.

## test: runs all tests
test:	
	@echo "Testing..."
	@env GRPC_ENDPOINT=${GRPC_ENDPOINT} go test -p 1 -timeout 300s ./...
	

