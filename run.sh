
#!/usr/bin/env bash

set -euo pipefail

# Répertoires
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_DIR="$ROOT_DIR/server"
PLUGIN_DIR="$ROOT_DIR/plugin-qgis"

echo "=================================="
echo " Building QGIS extension"
echo "=================================="

# 1. Compilation Linux x86-64
echo "[1/4] Building Linux binary..."
cd "$SERVER_DIR"

GOOS=linux GOARCH=amd64 go build -o simulation ./cmd/simulation
mv simulation "$PLUGIN_DIR/server/bin/linux/"

# 2. Compilation Windows x86-64
echo "[2/4] Building Windows binary..."

GOOS=windows GOARCH=amd64 go build -o simulation.exe ./cmd/simulation
mv simulation.exe "$PLUGIN_DIR/server/bin/windows/"

# 3. Copie des données
echo "[3/4] Copying data files..."

cd "$ROOT_DIR"
cp -rn "$SERVER_DIR/data" "$PLUGIN_DIR/server/"

# 4. Création de l'archive ZIP
echo "[4/4] Packaging QGIS plugin..."

rm -f "$ROOT_DIR/plugin.zip"

(
	cd "$ROOT_DIR"
	zip -r "$ROOT_DIR/plugin.zip" "$(basename "$PLUGIN_DIR")" -x "*/.*"
)

echo "=================================="
echo " Build completed successfully!"
echo " Archive: plugin.zip"
echo "=================================="