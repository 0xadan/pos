# Análisis — T-AND3-02

## En alcance
- **RF-57 (celular):** publicar de 1 a 6 ofertas vigentes con *Compartir*: imagen y texto. «Proponer con IA» solo propone el texto.
- **CU-04**, pasos 2 a 5 y sus excepciones: producto sin foto, y celular sin Compartir (se guarda la imagen).
- **HU-11 `@AND-3`** y **CP-27** (*Acepta*): se abre el menú Compartir con imagen y texto.
- Flujo aprobado: `docs/diseno/android/02-app-flow.md` §8, y la lámina «Publicar con Compartir» de `04b`.

## Fuera de alcance
- Crear o activar la oferta en el celular (el borrador es de T-AND1-04; se activa en la PC).
- «+ Otra foto del catálogo» y guardar diseños: la lámina del celular no los dibuja. En la PC siguen igual.
- El logo del comercio: está en `docs/ideas.md`, lo decide el Dueño.

## Ya existe
- Backend: la pieza con varias ofertas, su texto, el texto con IA y marcar publicada. Solo falta abrirlas al celular.
- PC: el dibujo de la imagen, en lista y sin fotos de los productos.

## Huecos, decididos por delegación
1. **Quién:** solo el Dueño, como en la PC.
2. **Diseños:** la lámina dice «2 de 4» y no dice cuáles. Dos con foto de 1080×1350 (azul y claro), la lista de la PC y el Estado con foto.
3. **Cuándo queda publicada:** cuando el Dueño contesta «Sí» a «¿La publicaste?». El celular no puede saber si se mandó.
