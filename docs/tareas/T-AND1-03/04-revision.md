# Revisión — T-AND1-03

Revisores: alcance, seguridad, caja, disenador

Ronda 1: ningún bloqueante. Ronda 2 (caja y disenador, los que marcaron algo importante en el código): todo resuelto.

## Importantes
1. **caja** `lib/asistenteVista.ts`: salir y volver mientras contesta perdía la respuesta. → El estado informa la conversación en curso y se abre.
2. **caja** `lib/asistenteVista.ts`: si no se podía abrir otra conversación, la pregunta siguiente iba a una que no se veía. → Se queda en la que se ve.
3. **caja** `lib/asistente.ts`: con la llave vencida decía «Algo falló», sin camino al PIN. → Vuelve a pedir el PIN.
4. **disenador**: márgenes de «Datos usados» y miniatura de la foto. → Corregidos.
5. **alcance**: «Armar una oferta con estos» (RF-83) queda fuera sin tarea que lo cubra. → Anotado en `DELEGADO-20261230.md` y `PARA-EL-DUENO.md`.

## Menores
- **seguridad**: `no-store` en lo que es solo del Dueño; `/api/ia/estado` y una llave que ya no vale, sumados a la prueba. Corregidos. El
  vencimiento a los 15 minutos lo prueban las pruebas de la llave.
- **seguridad** (dudaba): el corte de 15 s del servidor frenaba una foto subida despacio. Corregido, con prueba.
- **caja**: cancelar mientras sube la foto, y «Cargala» que quedaba al quitarla. Corregidos.
- **disenador**: conversación en una línea, tilde en la abierta, sin sugeridas con un aviso, sin «Datos usados: leer boleta». Corregidos.
- **alcance**: desvíos anotados en `03-implementacion.md`.

## Ronda 2, menores nuevos
- **caja**: cancelar justo cuando la respuesta ya venía la descartaba; y dos toques seguidos con falla en el segundo. Corregidos, con prueba.
  Estas dos correcciones no las volvió a mirar un revisor (tope de dos rondas).
