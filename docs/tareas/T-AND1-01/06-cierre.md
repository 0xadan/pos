# Cierre — T-AND1-01

**Estado: cerrada salvo [Persona].** No se tilda en el plan hasta tener el resultado de `persona.md`.

## Qué se hizo
- Entrada aparte para los celulares (`127.0.0.1:7071`), detrás de Tailscale y con una lista cerrada de rutas.
- Configuración › Dispositivos: vincular con código y QR, lista y baja.
- App del celular: se instala, abre con la PC apagada y avisa si hay una versión nueva. Cada persona entra con su PIN; el del Dueño se vuelve a pedir a los 15 minutos o al cerrar la app.
- Los PIN malos de un celular no bloquean la caja, y cambiar un PIN saca a esa persona de los celulares.
- `configurar-celulares.sh`, con `--quitar` y vuelta atrás si algo falla. Renglón «Celulares» en Diagnóstico.

## Qué quedó fuera
- El contenido de las cinco secciones (T-AND1-02).
- «Solo Faltantes» para el Cajero en Compras, hasta que esa sección tenga contenido.

## Mensajes de commit propuestos
Primero el documento maestro, solo, con `POS_DOC_APROBADO=1`:
```text
Docs: aplica propuestas 0170 y 0171
```
Después, la tarea:
```text
T-AND1-01: acceso desde el celular por Tailscale y app instalable
```
No van: `docs/tareas/SIM-20261228`, `docs/tareas/SIM-20261229` ni `docs/diseno/desde-cero/propuestas-2026-12-29`.

## Pasos [Persona]
`persona.md`: contratar Tailscale, preparar la PC y hacer 10 pruebas con un celular real.

## Aprobación
- Dueño aprobó el commit: 2026-12-29 («Si») · Documento maestro: `0db8e367` · Tarea: el commit siguiente
