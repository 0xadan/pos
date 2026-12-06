#!/usr/bin/env bash
# Arma dist/pos-medicion/ para llevar en un pendrive a la PC del local y
# medir las dos opciones de interfaz (ADR 0001, parte c [Persona]): binario
# con la interfaz embebida, config/, scripts de kiosco y medición, y el
# .deb / AppImage de Tauri si se compilaron (make build-tauri). Lo llama
# make paquete-medicion después de make build. T-PC1-08 (b).
set -euo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DESTINO="$RAIZ/dist/pos-medicion"
BINARIO="$RAIZ/dist/pos-server"
BUNDLE="$RAIZ/frontend/src-tauri/target/release/bundle"

[[ -x "$BINARIO" ]] || {
	echo "paquete: falta $BINARIO; corré make build" >&2
	exit 1
}

rm -rf "$DESTINO"
mkdir -p "$DESTINO/tauri"
cp "$BINARIO" "$DESTINO/"
cp -r "$RAIZ/config" "$DESTINO/config"
cp "$RAIZ/scripts/interfaz/kiosco.sh" "$RAIZ/scripts/interfaz/medir-ram.sh" "$DESTINO/"
chmod +x "$DESTINO/kiosco.sh" "$DESTINO/medir-ram.sh" "$DESTINO/pos-server"

hay_tauri=0
for f in "$BUNDLE"/deb/*.deb "$BUNDLE"/appimage/*.AppImage; do
	[[ -f "$f" ]] || continue
	cp "$f" "$DESTINO/tauri/"
	hay_tauri=1
done
if ((hay_tauri == 0)); then
	rmdir "$DESTINO/tauri"
	echo "paquete: aviso: no hay .deb ni AppImage de Tauri (make build-tauri, en Mint). Solo se puede medir el kiosco." >&2
fi

cat >"$DESTINO/LEEME.txt" <<'EOF'
Medición de la interfaz de la caja (ADR 0001, RNF-02 y CP-46)
=============================================================

Copiá esta carpeta a la PC del local (por ejemplo a ~/pos-medicion-pendrive)
y abrí una terminal en ella. Los datos de prueba quedan en ~/pos-medicion.

1. Reiniciá la PC, iniciá sesión y no abras nada más. Entonces:
     ./medir-ram.sh reposo

2. La primera vez, creá la carpeta de datos:
     mkdir -p -m 0700 $HOME/pos-medicion/datos/secretos
   Arrancá el backend (deja la terminal abierta):
     POS_IMPRESORA=falso POS_DIR_DATOS=$HOME/pos-medicion/datos POS_DIR_CONFIG=$PWD/config ./pos-server
   La primera vez, antes, cargá el PIN del Dueño:
     POS_DIR_DATOS=$HOME/pos-medicion/datos POS_DIR_CONFIG=$PWD/config ./pos-server dueno-pin

3. Kiosco: en otra terminal, ./kiosco.sh
   Emparejá con el PIN, andá a "Prueba de memoria" (#/prueba-ram), esperá un
   minuto y en otra terminal:
     ./medir-ram.sh kiosco
   Después "Prueba de teclas" (#/prueba-teclas): apretá cada tecla y probá los
   gestos. Anotá las que no se tildan o abren algo. Salir: Alt+F4.

4. Tauri: instalá el .deb de la carpeta tauri (sudo apt install ./tauri/*.deb)
   o usá el AppImage, abrilo (pos-caja) y repetí el paso 3 con:
     ./medir-ram.sh tauri

5. Reiniciá la PC con cada opción y fijate que no vuelva a pedir el PIN.

Las filas para el ADR quedan en ~/pos-medicion/filas.md.
EOF

echo "Paquete listo en $DESTINO"
