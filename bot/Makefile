DEPLOY_USER=andy
DEPLOY_HOST=91.185.85.207
DEPLOY_PATH=/home/andy
APP_NAME=bot

build-linux:
	GOOS=linux GOARCH=amd64 go build -o bin/linux/$(APP_NAME) cmd/main.go

deploy:
	scp ./bin/linux/$(APP_NAME) $(DEPLOY_USER)@$(DEPLOY_HOST):$(DEPLOY_PATH)/$(APP_NAME)

run-remote:
	ssh $(DEPLOY_USER)@$(DEPLOY_HOST) "cd $(DEPLOY_PATH) && nohup ./$(APP_NAME) > log.txt &" &

kill-remote:
	ssh $(DEPLOY_USER)@$(DEPLOY_HOST) "pkill $(APP_NAME)" 

deploy-run: kill-remote deploy run-remote