# Revisión — T-PC4-01

Revisores: alcance, dinero, datos, caja, pruebas, seguridad. Ronda 1.

## BLOQUEANTE
- B1 (pruebas) `cmd/server/balanza.go formatoBalanzaDe`: sin prueba con formato no por defecto (`decimales`, `valor: peso`, prefijos múltiples). → prueba + corrección si hace falta.

## IMPORTANTE (a corregir)
- I1 (seguridad) ruta de `archivo_plu` solo exige absoluta: exigir ruta limpia (`filepath.Clean`), extensión `.csv` o `.txt`, y rechazar rutas dentro de la carpeta de secretos, de config o de la base.
- I2 (datos) con la balanza apagada o al cambiar la ruta en caliente no se pide exportación: publicar el evento (`PublicarSiNoHayPendiente`) al arrancar con balanza conectada y en `Aplicar`.
- I3 (datos) política del outbox con 10 intentos: usar un tope mayor o sin tope práctico para la exportación de PLU (carpeta de red caída).
- I4 (pruebas) PLU de borde 100 y 399 sin prueba en servicio; `Despertar` sin verificar; verificador `refVerificador` tautológico en `LeerEtiquetaBalanza`.
- I5 (caja) texto de Balanza.svelte: aclarar que pide PIN.

## Decisiones / no se corrige
- Exportar sin PIN: RN-21 no lista la exportación de PLU; idempotente y derivada del catálogo. Queda anotado en el ADR 0050.
- Rango PLU 100–399 fijo: constante nombrada con cita al maestro (menor, se hace).
- Menores restantes (tmp huérfano, `Archivo` en la respuesta, importador sin PLU, mensaje largo en pantalla): se anotan, sin cambio.
- Faltan ADR 0050, propuesta 0035, CHANGELOG y CLAUDE.md: son de F6.

## Ronda 1 — resultado
B1: la prueba pasó sin cambios de producción (el mapeo ya era correcto). I1–I3, I4 e I5 corregidos. Dos pruebas se ajustaron por error evidente: `filepath.Join` limpiaba el `..` y `TestRunNoCreaCarpetas` no admitía `balanza/plu.csv`. Pedido del Dueño: pesables en el ticket con nombre y peso en `text-3xl`.
