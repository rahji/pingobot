BINARY_NAME=pingobot
 
all: build
 
build:
	mkdir -p ./bin
	go build -o ./bin/${BINARY_NAME} main.go
	sudo setcap cap_net_raw=+ep ./bin/${BINARY_NAME}
test:
	go test -v main.go
run:
	mkdir -p ./bin
	go build -o ./bin/${BINARY_NAME} main.go
clean:
	go clean
	rm ./bin/${BINARY_NAME}
