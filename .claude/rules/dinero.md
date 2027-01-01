---
paths:
  - "backend/internal/shared/dinero/**"
  - "backend/internal/catalogo/**"
  - "backend/internal/ofertas/**"
  - "backend/internal/pos/**/*rentabilidad*"
  - "backend/internal/pagos/**/*comision*"
  - "backend/cmd/server/*{rentabilidad,comision}*.go"
  - "config/{rentabilidad,combos,salud}.json"
  - "frontend/src/lib/{dinero,aumento,margenOferta,costoVista,costoImpuestos,precioOferta,precioPanel,precioProducto,grupoPrecio,gruposPrecioApi,rentabilidad,comisiones}*.ts"
  - "frontend/src/components/{productos,rentabilidad,costo}/**"
  - "frontend/src/components/**/*Comision*"
---
# Dinero, precios y rentabilidad

Se carga sola al leer o editar un archivo de este tema: importes, redondeo, grupos de precio y rentabilidad. Índice de reglas: `docs/sistema/README.md`.

## Dinero y redondeo

- **Dinero en centavos `int64`**, cantidades en milésimas y porcentajes en puntos básicos. Nada de `float` para importes. El redondeo (al centavo, **mitad lejos de cero**) vive solo en `shared/dinero`. El redondeo de precios calculados (costo + margen, aumento por %, ofertas que arma el sistema) va al múltiplo más cercano; la mitad exacta sube y el mínimo es un múltiplo (RF-40, propuesta 0115, ADR 0110); los cobros no se redondean. El redondeo nunca deja un precio por debajo del costo cargado: va el primer múltiplo igual o mayor al costo (sin costo no hay piso). En un aumento masivo se puede elegir otro múltiplo solo para esa vez (también al más cercano); al bajar precios, el redondeo nunca deja un precio más alto que el anterior, y al subirlos nunca lo deja igual ni más bajo (va el múltiplo siguiente); el costo nunca se redondea al múltiplo (propuesta 0091). El costo estimado de RN-17 (`dinero.CostoEstimado`) sigue redondeando hacia arriba (ADR 0055).

## Grupos de precio

- **Grupos de precio** (RF-93, ADR 0081): el precio, el costo y `costo_real` de un producto agrupado son una copia de los del grupo. Todo cambio de precio o costo deja historial y propaga al grupo en la misma transacción; nada fuera de `catalogo` escribe esos campos. Un camino nuevo usa `cambiarPreciosTx` dentro de `enTxConPrecios`, que avisa a `ofertas` una sola vez al final (ADR 0153, RN-25: una oferta que queda bajo el costo se apaga); la ficha, los grupos y los genéricos llegan por `guardar` o `cambiarPreciosGrupoTx` (lista completa en `docs/sistema/flujos/cambio-de-precio.md`). Una oferta PRECIO o CANTIDAD puede ser de todo el grupo (`oferta.grupo_precio_id`, ADR 0134): `oferta_item` la mantienen al día dos triggers mientras no termine, se evalúa y se anuncia como un producto (`Oferta.ComoUno`) y por cantidad los productos se mezclan.

## Rentabilidad

- Rentabilidad neta y mapa de productos (RF-22, RN-26, ADR 0055): sin dependencias nuevas ni consultas nuevas a Mercado Pago; la comisión real sale de `fee_details` de `GET /v1/payments/search`; umbrales del mapa en `config/rentabilidad.json` (se lee al arrancar; uno inválido usa los valores por defecto y queda en el registro, igual que `combos.json` y `salud.json`; ADR 0075). La comisión que informa Mercado Pago de cada pago, también de QR y Point, se guarda en `comision_informada` y se compara con la cargada para avisar en Hoy; «Usar desde hoy» es el alta de comisión con PIN (ADR 0127).
