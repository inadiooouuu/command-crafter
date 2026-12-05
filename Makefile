# ==========================
# Build Crafter Binary
# ==========================
build-crafter:
	go build -o crafter

# ==========================
# Install Crafter Globally
# ==========================
install:
	@$(MAKE) build-crafter
	@sudo mv ./crafter /usr/local/bin/crafter
	@mkdir -p "$$HOME/.crafter/bin"
	@RC_FILE="$$HOME/.profile"; \
	case "$$SHELL" in \
		*/zsh) RC_FILE="$$HOME/.zshrc" ;; \
		*/bash) RC_FILE="$$HOME/.bashrc" ;; \
	esac; \
	if ! grep -qs '\.crafter/bin' "$$RC_FILE"; then \
		echo 'export PATH="$$PATH:$$HOME/.crafter/bin"' >> "$$RC_FILE"; \
		echo "Added ~/.crafter/bin to $$RC_FILE. Run: source $$RC_FILE"; \
	fi
	@echo "Crafter installed successfully! Run 'crafter --help' to verify."

# ==========================
# Build and Run Crafter
# ==========================
run-crafter:
	@$(MAKE) build-crafter
	@./crafter
