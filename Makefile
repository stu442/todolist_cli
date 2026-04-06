APP_NAME=todo
CMD_PATH=./cmd/todo
INSTALL_DIR=$(HOME)/.local/bin

.PHONY: build run install update uninstall

build:
	go build -o $(APP_NAME) $(CMD_PATH)

run:
	go run $(CMD_PATH)

install:
	mkdir -p $(INSTALL_DIR)
	go build -o $(INSTALL_DIR)/$(APP_NAME) $(CMD_PATH)
	chmod +x $(INSTALL_DIR)/$(APP_NAME)

update: install

uninstall:
	rm -f $(INSTALL_DIR)/$(APP_NAME)
