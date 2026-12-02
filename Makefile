# Build, deploy and run family-dash on the Raspberry Pi Zero W.
# `make help` lists the targets. Everything runs from your Mac over SSH.
HOST      ?= familydash
# Install directory on the Pi, relative to the login user's home.
DIR       ?= family-dash
CONFIG    ?= sources.local.json
BIN       := family-dashboard-pi
SERVICE   := family-dashboard
SSH       := ssh $(HOST)

.DEFAULT_GOAL := help
# deploy runs its steps in order; never run them in parallel.
.NOTPARALLEL:
.PHONY: help test lint build-pi push-binary push-config install-service deploy deploy-config \
        start stop restart status logs logs-last doctor setup-sudo setup-updates updates-status

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

test: ## Run the tests (sensors/test.sh)
	sh sensors/test.sh

lint: ## Run the linter (sensors/lint.sh)
	sh sensors/lint.sh

build-pi: ## Cross-compile the Pi binary (ARMv6, no cgo)
	GOOS=linux GOARCH=arm GOARM=6 CGO_ENABLED=0 go build -o $(BIN) ./cmd/family-dashboard
	@ls -l $(BIN)

push-binary: build-pi ## Copy the binary to the Pi (atomic rename; the old one keeps running until restart)
	$(SSH) 'mkdir -p $(DIR) && umask 022 && cat > $(DIR)/$(BIN).new && chmod 755 $(DIR)/$(BIN).new && mv -f $(DIR)/$(BIN).new $(DIR)/$(BIN)' < $(BIN)

push-config: ## Copy the config file to the Pi (mode 600; it holds private calendar URLs)
	$(SSH) 'mkdir -p $(DIR) && umask 077 && cat > $(DIR)/$(CONFIG).new && mv -f $(DIR)/$(CONFIG).new $(DIR)/$(CONFIG)' < $(CONFIG)

install-service: ## Install and enable the systemd unit (needs sudo on the Pi)
	@user=$$($(SSH) id -un) && home=$$($(SSH) 'echo $$HOME') && \
	sed -e "s|@USER@|$$user|g" -e "s|@DIR@|$$home/$(DIR)|g" -e "s|@BIN@|$(BIN)|g" -e "s|@CONFIG@|$(CONFIG)|g" deploy/$(SERVICE).service.in | \
	$(SSH) 'sudo tee /etc/systemd/system/$(SERVICE).service >/dev/null && sudo systemctl daemon-reload && sudo systemctl enable $(SERVICE)'

deploy: test lint push-binary push-config install-service restart status ## Test, lint, build, copy binary + config, install the unit, restart

deploy-config: push-config restart status ## Copy only the config and restart (e.g. after a calendar link changed)

start: ## Start the service
	$(SSH) 'sudo systemctl start $(SERVICE)'

stop: ## Stop the service (the panel is put to sleep and keeps its image)
	$(SSH) 'sudo systemctl stop $(SERVICE)'

restart: ## Restart the service
	$(SSH) 'sudo systemctl restart $(SERVICE)'

status: ## Show the service status
	$(SSH) 'systemctl status $(SERVICE) --no-pager'

logs: ## Follow the service log (Ctrl-C to stop)
	ssh -t $(HOST) 'journalctl -u $(SERVICE) -f -o cat'

logs-last: ## Show the last 200 log lines
	$(SSH) 'journalctl -u $(SERVICE) -n 200 --no-pager -o cat'

doctor: ## Check SSH, the sudo rule and the spi/gpio groups on the Pi
	$(SSH) 'echo "ssh ok: $$(id -un)@$$(hostname) $$(uname -m)"; sudo -n systemctl daemon-reload && echo "sudo rule ok" || echo "no sudo rule: run make setup-sudo"; echo "groups: $$(id -nG)"'

setup-sudo: ## One-time: let the Pi user manage this service without a sudo password (asks for the Pi password once)
	ssh -t $(HOST) 'sc=$$(command -v systemctl) && tee=$$(command -v tee) && f=$$(mktemp) && \
	echo "$$(id -un) ALL=(root) NOPASSWD: $$sc start $(SERVICE), $$sc stop $(SERVICE), $$sc restart $(SERVICE), $$sc enable $(SERVICE), $$sc daemon-reload, $$tee /etc/systemd/system/$(SERVICE).service" > $$f && \
	sudo visudo -cf $$f && sudo install -m 440 -o root -g root $$f /etc/sudoers.d/$(SERVICE) && rm -f $$f && echo "sudoers rule installed"'

setup-updates: ## One-time: nightly Debian (Raspbian) updates at 03:30, reboot only if needed (asks for the Pi password once)
	scp deploy/setup-updates.sh $(HOST):/tmp/family-dash-setup-updates.sh
	ssh -t $(HOST) 'sudo sh /tmp/family-dash-setup-updates.sh; rc=$$?; rm -f /tmp/family-dash-setup-updates.sh; exit $$rc'

updates-status: ## Show the update timers, the recent update log and whether a reboot is pending
	$(SSH) 'systemctl list-timers "apt-daily*" --no-pager; echo; tail -n 15 /var/log/unattended-upgrades/unattended-upgrades.log 2>/dev/null || echo "(no unattended-upgrades log yet)"; echo; if [ -e /run/reboot-required ]; then echo "reboot pending"; else echo "no reboot pending"; fi; echo "upgradable packages: $$(apt list --upgradable 2>/dev/null | grep -c upgradable)"'
