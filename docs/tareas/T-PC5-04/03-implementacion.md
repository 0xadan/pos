# Implementación — T-PC5-04

- Migración 0038 (`producto.foto_path` con CHECK), `catalogo`: validación, recodificación sin EXIF con orientación, servicio con CAS, adaptador de disco atómico, rutas `POST/GET/DELETE /api/productos/{id}/foto`, `foto_url` en producto y panel.
- `compras_ia`: `LLM.QuitarFondo` (Gemini y falso), `ValidarFotoSinFondo`, servicio `QuitarFondo`, ruta `POST …/foto/quitar-fondo`, `modelo_imagen` opcional.
- `cmd/server`: cableado; la carpeta `fotos/` se crea al guardar la primera (10.1: `run` no crea carpetas; desvío del plan, que decía «al arrancar»).
- Desvío: el puente es `compras_ia/adaptadores/catalogo/fotos.go` (no `lector.go`).
- Tras la revisión: `QuitarFoto` devuelve `ErrFotoCambio` si el CAS no cambia nada; tope de 24 MiB a lo que va a la IA; pruebas HTTP de cada error de quitar-fondo (`fondo_test.go`).
