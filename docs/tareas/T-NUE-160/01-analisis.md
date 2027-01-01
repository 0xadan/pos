# Análisis — T-NUE-160 Descuento por monto

## Tarea (del plan, línea 452)
> Un porcentaje cuando la compra llega a un importe, con el aviso «Le faltan $X para el N % de descuento» y la devolución parcial recalculada (propuesta 0192, decisión 3). Usa la lista de participantes de T-NUE-159. Láminas: P-Oferta-monto, C-Venta-descuento-por-monto, C-Venta-falta-para-descuento (1920). *Acepta:* CP-136, CP-137, CP-144, CP-145.

Marcas: ninguna. Etapa POST (el Dueño ordenó empezarla el 2026-12-31). No hay escenarios Gherkin: el criterio son los CP.

## En alcance
| ID | Qué pide (resumen) | Parte |
| :--- | :--- | :--- |
| RF-14 | Tipo «Por monto»: %, importe mínimo, margen mínimo, vigencia y días; solo Dueño y solo PC | solo monto |
| RF-84 | Misma tarjeta, sin «Agregar»; un solo aviso (el que más ahorra; en monto, el descuento del ticket actual) | parte monto |
| RN-18 | Se calcula al final; base con ofertas aplicadas, sin señas/envases/recargos; un AJUSTE por renglón participante sin otra oferta ni descuento; vale el mayor de dos montos y entre él y el descuento a mano al total; truncado al centavo; devolución recalculada | total |
| RN-31 | Piso por producto (margen mínimo y costo + comisión máxima transferencia/QR/tarjeta 1 pago); solo costo real; sin libres ni packs; control al cargar; quien sale no vuelve solo; aceptar uno audita; no se fuerza; anuncios «en productos participantes» | parte monto |
| RN-25 / RN-08 | Piso y AJUSTE por línea; prorrateo de los ajustes globales igual que hoy | lo que toca |
| RN-21 | `OFERTA_PRODUCTO_ACEPTADO` (sin PIN, solo Dueño) | monto |
| RN-30 | El encargado no arma descuentos por monto | total |
| 10.5 | `oferta_monto_aviso_pb` (9.000 = 90 %) | total |
| RF-95 | Sin sistema no se aplica; la copia del celular no lo lleva y «Vender» lo lista | verificar que 158/159 lo hicieron |

### Casos de prueba (*Acepta*)
- CP-136: 5 % desde $30.000; ticket $32.000 ($12.000 en oferta, $5.000 no participa): $750 sobre los renglones de $15.000; total $31.250.
- CP-137: con descuento a mano al total de $1.000 queda solo ese; con $500 queda el de $750.
- CP-144: devuelve los $12.000 en oferta; conserva $20.000, no llega: se le devuelven $11.250.
- CP-145: $20.000 de mercadería + $10.000 de envases: sin descuento.

### Reglas de CLAUDE.md
Centavos y `shared/dinero` (porcentaje truncado por renglón). NC nunca supera la factura. `clave_solicitud` en devoluciones (ya está). Outbox sin cambios. Offline en la PC. Auditoría. Mouse además de teclas; el cajero no ve costos. Migración solo hacia adelante. CHANGELOG y `docs/sistema/`.

## Fuera de alcance
- Apagado bajo costo → 157; escalera → 158; categoría, tabla de participantes y aceptación → 159; sorteo → 161 (su «total después de descuentos» sale de acá).
- Encargado y celular: no arman esta oferta. Venta sin sistema: no aplica.

## Qué se extiende (código)
- `ofertas/dominio` (Validar, piso, participantes) y `pos/dominio/ofertas*.go` (`AplicarOfertas`: paso final para MONTO; hoy calcula por oferta con productos fijos).
- `pos/dominio/ajustes.go`: el % a mano al total se calcula hoy sobre un total que ya traería el descuento por monto, y queda fijo en centavos.
- `pos/dominio/devolucion.go` (`ValidarDevolucion`) y su copia en `frontend/src/lib/devolucionCantidades.ts` (`montoDevolucion`): el front recalcula el importe solo, hay que alinearlo o pedirlo al backend.
- `pos/servicio/ofertas.go` `controlarDevolucionConOferta`: hoy obligaría a devolver junto todo lo que tiene AJUSTE de la oferta; MONTO tiene que quedar exceptuado (CP-144).
- Ticket y factura impresos y caja: un solo renglón con la suma; rentabilidad e informes usan el monto por línea devuelta; aviso de caja; lista y ficha de Ofertas.
- `fiscal`: no debería cambiar (la NC toma los tramos y ya controla el saldo); probar NC con pago mixto.

## Dependencias
- Usa: 157 (apagado), 158/159 (tipos nuevos en la base, piso por producto, `OFERTA_PARTICIPANTE`, aceptación, pantalla). Verificar que exista `oferta.monto_minimo_centavos`; si no, migración acá.
- Deja: total con descuentos para 161.

## Huecos y decisiones (recomendada = la que no pierde plata)
«Maestro» = conviene propuesta de cambio (no se edita).

| # | Hueco | Recomendación | Maestro |
| :--- | :--- | :--- | :--- |
| 1 | Devolución donde lo que trae vale menos que el descuento perdido (devuelve $100 y pierde $1.500) | Rechazar: «Con esto no queda plata para devolver: devolvé más o hacé la devolución total». Nunca $0 ni negativo, ni cobro extra | sí |
| 2 | Devoluciones siguientes, ya perdido el descuento | El descuento se descuenta una sola vez; lo conservado vuelve a valer sin él. Invariante: lo devuelto acumulado = pagado − precio de lo conservado; la total devuelve exacto el remanente. Se deriva o se guarda (arquitecto) | sí |
| 3 | «Conserva» si aún llega | No cambia el descuento de lo conservado: se devuelve lo pagado por cada línea, sin redistribuir centavos | no |
| 4 | Cómo se mide lo conservado y con qué regla | La de la venta (importe mínimo y % congelados en ella), aunque la oferta haya cambiado o terminado; sin señas, envases ni recargos; descuento a mano por renglón ya restado | sí |
| 5 | Importe libre y líneas sin costo | Suman para llegar al monto; no reciben descuento | no |
| 6 | Etiqueta con importe impreso (RN-18 lo dice junto a categoría) | Tampoco recibe el de monto; sí suma. Pesable por gramos o importe tecleado: recibe (como la lámina) | sí |
| 7 | Cuándo se fija si un renglón participa | Al cargar la línea (costo y precio de ese momento) y queda guardado; unidades nuevas de un producto que salió no se agrupan en la línea que participa | no |
| 8 | Oferta que empieza, termina o se apaga con ticket abierto o en espera | Las líneas ya con descuento lo conservan mientras el ticket llegue al monto; líneas nuevas no. Si al terminar no había llegado, no hay descuento | sí |
| 9 | Descuento a mano al total que pierde (CP-137) | Se guarda pero no suma; vuelve si el de monto cae. Antes de aplicar, la previa lo dice. El % a mano se calcula sobre el total sin el descuento por monto y se recompara en cada cambio; empate: queda el de monto | sí |
| 10 | Recargo a mano y % | Se calcula sobre el total ya con el descuento ganador; no cuenta para el mínimo | no |
| 11 | Cobro parcial o en espera de pago | El descuento queda fijo desde que se abre el cobro; el recargo de cuotas no lo cambia | no |
| 12 | Producto nuevo o que consigue costo después | No participa hasta que el Dueño lo acepte (igual que categoría) | sí |
| 13 | Aviso: cuándo sale | Desde el 90 %, si el descuento de hoy sería > 0 y le gana al a mano; «No, gracias» lo calla en ese ticket; registrar mostrado, y aceptado si el ticket llega | no |
| 14 | Dos montos: cuál avisa si ninguno o uno ya está alcanzado | El que más ahorra sobre el ticket actual; nunca ofrece uno que descuente menos que el aplicado | no |
| 15 | «Ganás con este ticket de ejemplo» y «Cómo le fue» | Ejemplo: último ticket real que llega al monto; si no hay, sin panel. «Cómo le fue» con datos reales, período igual anterior | no |
| 16 | Botones «Hacer el cartel» y «Publicar en WhatsApp» | Entran (están dibujados), con «en productos participantes» y sin precios por producto | no |

## Estados sin lámina (para el diseñador)
1. Ficha nueva sin datos (título por defecto «5 % llevando $30.000 o más»), errores de campo, sin ticket de ejemplo, borrador y terminada.
2. Ficha: ningún producto queda afuera / ninguno participa; producto nuevo o que vuelve a cumplir, con «Aceptar».
3. Caja: descuento a mano que gana (sin renglón de monto) y previa del descuento a mano que no suma.
4. Devolución parcial que hace perder el descuento (renglón «menos el descuento que ya no corresponde») y el rechazo del hueco 1.
5. Ticket y factura impresos con «Descuento 5 % sobre $X» (hay texto en RN-18, sin lámina); cartel del descuento por monto.
6. La lista con «Salió 1 producto» ya está en P-Ofertas-tipos-nuevos; no hay que dibujarla.

## Riesgos
- Devolver de más: segunda devolución que no recuerda el descuento perdido, o front y backend con cuentas distintas.
- Devolver de menos: restar el descuento dos veces (hueco 2). Probar secuencias completas de a una línea, por cantidades y por gramos, con ajuste global y pago mixto o fiado.
- NC: el importe solo baja respecto de hoy; la última devolución tiene que coincidir con el saldo de las facturas (varias por venta).
- Ofertas existentes: la excepción en `controlarDevolucionConOferta` y el paso final en `AplicarOfertas` no pueden cambiarlas (correr los vectores de ofertas).
- Rendimiento: el piso de ~1.300 productos para la lista y el aviso en cada escaneo.
