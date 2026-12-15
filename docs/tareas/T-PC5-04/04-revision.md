# Revisión — T-PC5-04 (ronda 1)

Revisores: seguridad, datos, alcance.
- IMPORTANTE (datos): `QuitarFoto` ignoraba el resultado del CAS → corregido.
- IMPORTANTE (seguridad): sin tope de tamaño de lo que va a la IA → corregido (24 MiB).
- MAYOR (alcance): faltaban pruebas HTTP de los errores de quitar-fondo → agregadas (`compras_ia/adaptadores/http/fondo_test.go`).
- Aceptados/anotados: la espera del semáforo de decodificación usa `context.Background()`; `orientar` por píxel es lento a 16 Mpx; sin auditoría de subir/quitar (no es RN-21, H5); `FijarFoto` no toca `updated_at`; `Leer` sin tope (nombre validado por patrón y CHECK).
- Sin bloqueantes abiertos. revisor-pruebas (mutaciones) no se corrió por tiempo: queda para el cierre de etapa.
