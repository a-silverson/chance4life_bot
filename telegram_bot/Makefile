DEPLOY_USER=andy
DEPLOY_HOST=91.185.85.207
DEPLOY_PATH=/home/python_bot

copy:
	scp  -r . $(DEPLOY_USER)@$(DEPLOY_HOST):$(DEPLOY_PATH)

copy-main:
	scp  -r bot.py $(DEPLOY_USER)@$(DEPLOY_HOST):$(DEPLOY_PATH)

copy-inlines:
	scp  -r database.py $(DEPLOY_USER)@$(DEPLOY_HOST):$(DEPLOY_PATH)