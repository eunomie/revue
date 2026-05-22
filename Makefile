.PHONY: ui build install clean docker dev

# Build the React frontend (Vite) into ui/dist, which the Go binary embeds.
# Vite empties ui/dist on build; restore the tracked .gitkeep so go:embed and a
# clean working tree are preserved.
ui:
	cd ui && npm install && npm run build:fast
	touch ui/dist/.gitkeep

# Build the self-contained server binary (requires `make ui` output).
build: ui
	go build -o revue .

install: ui
	go install .

# Run the Vite dev server with hot reload (proxies /api to a running ./revue).
dev:
	cd ui && npm run dev

clean:
	rm -f revue
	rm -rf ui/dist/*
	touch ui/dist/.gitkeep

docker:
	docker build -t revue .
