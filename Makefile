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
	@echo "Crafter installed successfully! Run 'crafter --help' to verify."

# ==========================
# Build and Run Crafter
# ==========================
run-crafter:
	@$(MAKE) build-crafter
	@./crafter
