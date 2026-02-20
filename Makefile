BINARY    := wakatime-copilot
INSTALL   := $(HOME)/.local/bin
BASHRC    := $(HOME)/.bashrc
ZSHRC     := $(HOME)/.zshrc

.PHONY: build install setup-shell uninstall

build:
	go build -o $(BINARY) ./cmd/main.go

install: build
	mkdir -p $(INSTALL)
	cp $(BINARY) $(INSTALL)/$(BINARY)
	@echo "✓ Installed to $(INSTALL)/$(BINARY)"

setup-shell:
	@if grep -q 'wakatime-copilot' $(BASHRC) 2>/dev/null; then \
		echo "✓ Shell integration already in $(BASHRC)"; \
	else \
		cat shell/copilot-wrapper.bash >> $(BASHRC); \
		echo "✓ Added shell integration to $(BASHRC)"; \
	fi
	@if [ -f $(ZSHRC) ] && ! grep -q 'wakatime-copilot' $(ZSHRC) 2>/dev/null; then \
		cat shell/copilot-wrapper.zsh >> $(ZSHRC); \
		echo "✓ Added shell integration to $(ZSHRC)"; \
	fi

# One-shot: build + install + setup shell
setup: install setup-shell
	@echo ""
	@echo "✓ Done! Restart your shell or run: source ~/.bashrc"

uninstall:
	rm -f $(INSTALL)/$(BINARY)
	@sed -i '/# wakatime-copilot/,/^# end wakatime-copilot/d' $(BASHRC) 2>/dev/null || true
	@sed -i '/# wakatime-copilot/,/^# end wakatime-copilot/d' $(ZSHRC) 2>/dev/null || true
	@echo "✓ Uninstalled"
