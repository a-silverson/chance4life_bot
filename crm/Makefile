DEPLOY_USER=andy
DEPLOY_HOST=91.185.85.207
DEPLOY_PATH=/home/andy/crm

copy-back:
	scp docker-compose.yaml $(DEPLOY_USER)@$(DEPLOY_HOST):$(DEPLOY_PATH)
	scp  -r back $(DEPLOY_USER)@$(DEPLOY_HOST):$(DEPLOY_PATH)

run-back:
	ssh $(DEPLOY_USER)@$(DEPLOY_HOST) "cd $(DEPLOY_PATH) && sudo docker compose up back -d"

build-back:
	ssh $(DEPLOY_USER)@$(DEPLOY_HOST) "cd $(DEPLOY_PATH) && sudo docker compose build back"

stop-back:
	ssh $(DEPLOY_USER)@$(DEPLOY_HOST) "cd $(DEPLOY_PATH) && sudo docker compose down"

all: stop-back copy-back build-back run-back