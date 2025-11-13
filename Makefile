BINARY := bin/status-service
STORAGE := data/storage.txt
.PHONY: run build clean

run:
	go run main.go

build:
	mkdir -p bin
	go build -o $(BINARY) ./main.go

clean:
	rm -rf $(BINARY)

clean-storage:
	rm -rf $(STORAGE)