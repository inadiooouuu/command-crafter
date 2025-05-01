# ==========================
# Build Crafter Binary
# ==========================
build-crafter:
	go build -o crafter

# ==========================
# Build and Run Crafter
# ==========================
run-crafter:
	@$(MAKE) build-crafter
	@./crafter
