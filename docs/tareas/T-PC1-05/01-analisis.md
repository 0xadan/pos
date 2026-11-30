# Análisis — T-PC1-05 Catálogo y proveedores

*Acepta:* ABM por API con pruebas; cambiar un precio deja historial; no se pueden repetir referencia, código genérico ni PLU entre productos activos. Sin [Persona] ni [Bloquea].

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| RF-34 | `CODIGO_BARRA` (`codigo` PK, `producto_id`, `unidades_por_pack`, `precio_pack_centavos`) y su API. El uso del pack al escanear es T-PC1-10. |
| RF-37 | Historial, origen `MANUAL`; queda listo para los demás orígenes. |
| RF-59 | Genéricos: datos, carga inicial y edición por API. Venderlos es T-PC1-12. Inicial: 01 Fiambres, 02 Pan, 03 Facturas, 04 Verdulería, 05 Huevos, 06 Oferta; 07–09 libres. |
| RF-66 | Alta, baja y modificación de proveedores por API. |
| RF-54 (parte) | Solo ABM de `RUBRO` y `CATEGORIA`. `CUIT_RUBRO` es PC-3. |
| RN-17 | Solo guardar `margen_estimado_pb`, `margen_objetivo_pb` y `costo_real`. |
| RN-20 | Genérico en `01`–`09`, PLU en `100`–`399`. La búsqueda es T-PC1-10. |
| RN-21 | Cambio de precio o costo: sin PIN, `LOG_AUDITORIA` además del historial, misma transacción. |
| 7.2 | `PRODUCTO`, `CODIGO_BARRA`, `HISTORIAL_PRECIO` (solo agregado), `RUBRO`, `CATEGORIA`, `PROVEEDOR`. Maestros con `created_at`, `updated_at`, `deleted_at`. Referencia, genérico y PLU únicos entre activos. |

**Escenarios:** no cierra ningún `@PC-1` completo; deja precondiciones de HU-20 (alta de 'Distribuidora Sur'), HU-02 (PLU 101 Jamón cocido $12.000/kg, rubro Fiambrería), HU-01 (genérico 02 Pan) y HU-06 (historial).
**CP:** el *Acepta* no cita ninguno. Pruebas propias: ABM de las seis entidades; historial y auditoría al cambiar precio, precio/kg o costo (nada si no cambia; sin UPDATE/DELETE); unicidad entre activos, permitida contra dados de baja, rechazada al reactivar; código de barras repetido siempre rechazado.

## Reglas de CLAUDE.md
Centavos `int64` y puntos básicos, sin redondeo de precios escritos a mano; migración `0002` (`STRICT`, fechas UTC, sin tocar 0001); triggers de solo agregado; borrado lógico; API bajo `ProtegerOrigen` con errores `{"error":{"codigo","mensaje"}}`; offline; dominio en `internal/catalogo`; puerto `Reloj`; mensajes en rioplatense; pruebas que citan IDs; CHANGELOG. No aplican teclado, idempotencia externa, impresora ni secretos.

## Fuera de alcance
Pantalla de Productos, alta por EAN, aumento masivo y etiquetas (T-PC1-20) · importador (T-PC1-06) · IA (T-PC1-07) · caja, búsqueda por código y alta rápida (T-PC1-10/12/13) · pago a proveedores (T-PC1-18) · compras (T-PC1-21) · PIN de genéricos (T-PC1-24) · pantalla de Proveedores (sin tarea en el plan) · CUIT_RUBRO (PC-3) · PLU de balanza (PC-4) · ofertas, fotos, ganancia (PC-5) · agenda, stock, vencimientos, listas (PC-6).

## Dependencias
T-PC1-02 (dinero), T-PC1-03 (`EnTransaccion`, migraciones, auditoría), T-PC1-04 (usuario Dueño, `ProtegerOrigen`), fila «Caja PC» de `dispositivo`. Todas hechas.

## Preguntas bloqueantes (al Dueño)
1. Rubros y categorías iniciales. Recomendado: Almacén, Fiambrería, Panadería, Verdulería, con una categoría homónima en cada uno y "General" en Almacén.
2. Margen estimado y rubro de cada genérico 01–06. Rubros propuestos: 01 Fiambrería; 02 y 03 Panadería; 04 Verdulería; 05 y 06 Almacén.
3. ¿`referencia` obligatoria? Recomendado: opcional.

## Criterios propuestos (se confirman en la Parada 1)
4. `referencia` y códigos de barras: solo dígitos, 1–20.
5. Se rechazan referencias en rangos reservados (`01`–`09`, `100`–`399`).
6. NORMAL: precio obligatorio, sin genérico ni PLU. PRECIO_LIBRE: genérico obligatorio, sin precio ni PLU. PESABLE: PLU y precio/kg obligatorios. Importes ≥ 0; $0 permitido en NORMAL.
7. Sin precio calculado desde costo + margen en esta tarea.
8. El alta no genera historial; `precio_actualizado_en` = alta.
9. PLU solo se valida en 100–399, sin atarlo al rubro.
10. Genéricos sin PIN acá; lo agrega T-PC1-24 (deuda anotada).
11. Baja = `activo` 0 + `deleted_at`, reactivable si no choca (todos los maestros).
12. Código de barras de un producto dado de baja: se rechaza reutilizarlo con aviso; se puede quitar o mover.
13. Códigos de barras solo en NORMAL; pack con unidades > 1 y precio ≥ 0 o vacío.
14. Precio de pack: sin historial (el enum no lo admite), pero auditado.
15. Costo > 0 escrito a mano = real; 0 = estimado.
16. Margen estimado obligatorio en PRECIO_LIBRE; opcional en el resto (usa el de la categoría; se asume que "margen estimado de la categoría" = `margen_objetivo_pb`).
17. Categoría obligatoria; por defecto "General".
18. Cambio de tipo permitido, validando el tipo nuevo.
19. Proveedor: nombre obligatorio y único entre activos; CUIT opcional con dígito verificador; días de visita texto libre; sin auditoría.
20. Nombres de rubro y categoría únicos entre activos (sin distinguir mayúsculas; categoría dentro del rubro). No se da de baja con hijos activos.
21. Hasta T-PC1-08: usuario = Dueño, dispositivo = «Caja PC».
22. Marca: texto libre recortado.
23. Ubicación de `PROVEEDOR`: decide el arquitecto.
24. Columnas de etapas futuras: decide el arquitecto.
25. Genéricos 07–09 no se crean.

## Riesgos
Tamaño (conviene partir en a: catálogo y genéricos; b: proveedores) · índices únicos parciales entre activos (afectan RN-20 y T-PC1-06) · valores iniciales provisorios se corrigen por API o migración nueva · nombres estables de acciones de auditoría · sin sesiones, toda ruta actúa como el Dueño (mitigado por 127.0.0.1 y Host/Origin).
