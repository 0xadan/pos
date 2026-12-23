# Propuesta 0075 — Probar los equipos desde la pantalla, subir una lista y datos nuevos de Informes

- Estado: propuesta (2026-12-23; el backend ya está programado, falta aplicar al maestro)
- Detectada en: `docs/tareas/BACKEND-PENDIENTE.md` (rediseño)
- Sección del documento maestro: RF-39, RF-49, RF-64, RF-22, RN-21 y 10.4

## Motivo

Las pantallas nuevas ofrecen probar la impresora, el cajón y la balanza, subir una planilla en el primer uso, y ver la hora pico, la cantidad de cobros digitales y el margen sobre el costo. El maestro no lo decía. Detalle en el ADR 0088. No cambian entidades (7.2) ni hay rutas listadas en el maestro que tocar.

**[Persona], pendiente:** probar en la TM-T20II real, sin papel o con la tapa abierta, si acepta los bytes y los saca después. Si lo hace, hay que ajustar el texto de RF-39 (lo que ya se mandó puede salir más tarde).

## RF-39

Actual:

```
| **RF-39** | Pulso al cajón RJ11 cuando el cobro incluye efectivo y al registrar un retiro (`R`), ingreso de valores (`Alt+I`) o pago a proveedor (`Y`) (o con la tecla `G` cuando corresponda). La impresora debe estar encendida aunque no se imprima el ticket de venta. Si la impresora no recibe el pulso, se descarta a los 60 s de la confirmación: la venta no se toca y la caja avisa «No se pudo abrir el cajón. Revisá la impresora.». Se reintenta solo si no llegó ningún byte. | Should | PC-1 | OBJ-01 |
```

Propuesto:

```
| **RF-39** | Pulso al cajón RJ11 cuando el cobro incluye efectivo y al registrar un retiro (`R`), ingreso de valores (`Alt+I`) o pago a proveedor (`Y`) (o con la tecla `G` cuando corresponda). La impresora debe estar encendida aunque no se imprima el ticket de venta. Si la impresora no recibe el pulso, se descarta a los 60 s de la confirmación: la venta no se toca y la caja avisa «No se pudo abrir el cajón. Revisá la impresora.». Se reintenta solo si no llegó ningún byte. Desde Local y equipos y el primer uso, el Dueño puede imprimir una página de prueba (sin abrir el cajón) y abrir el cajón para probar la conexión 1 o 2 sin guardarla (PIN siempre); de a una prueba a la vez; si la impresora no responde se avisa y el sistema no reintenta. | Should | PC-1 | OBJ-01 |
```

## RN-21, tabla

Actual:

```
| Abrir cajón sin venta (`G`) | Sí | Sí |
```

Propuesto:

```
| Abrir cajón sin venta (`G`, o «Abrir cajón» en Local y equipos, que pide el PIN siempre) | Sí | Sí |
```

## RF-49

Actual:

```
| **RF-49** | Importador StarPOS: autodetección de separador (`,`/`;`) y codificación (Windows-1252/UTF-8), mapeo de columnas, reporte de duplicados y errores. Códigos con letras: si equivalen a un genérico (por ejemplo `Ver1356` = Verdulería) **no se importan** y quedan cubiertos por el genérico (`04`); el resto se renumera con un código libre. Códigos cortos que chocan con genéricos (`01`–`09`) o PLU (`100`–`399`) también se renumeran. Todo queda en el resumen. | Must | PC-1 | OBJ-04 |
```

Propuesto:

```
| **RF-49** | Importador StarPOS: autodetección de separador (`,`/`;`) y codificación (Windows-1252/UTF-8), mapeo de columnas, reporte de duplicados y errores. Códigos con letras: si equivalen a un genérico (por ejemplo `Ver1356` = Verdulería) **no se importan** y quedan cubiertos por el genérico (`04`); el resto se renumera con un código libre. Códigos cortos que chocan con genéricos (`01`–`09`) o PLU (`100`–`399`) también se renumeran. Todo queda en el resumen. En el primer uso se puede subir una planilla CSV (columnas «nombre» y «precio», hasta 10 MiB y 20.000 filas; importes a la argentina, «1.200» son mil doscientos): solo da de alta, nunca cambia lo que ya existe, y repetirla no duplica; dos filas sin código con el mismo nombre y distinto precio no se cargan y se avisan. Excel se guarda antes como CSV. | Must | PC-1 | OBJ-04 |
```

## RF-64

Actual:

```
| **RF-64** | Informe básico de ventas: por día, medio de pago, producto y rubro, con exportación CSV. | Must | PC-1 | OBJ-07 |
```

Propuesto:

```
| **RF-64** | Informe básico de ventas: por día, medio de pago, producto y rubro, con exportación CSV. El informe dice cuántos cobros hubo por medio (una devolución no cuenta) y la hora pico: las dos horas seguidas (hora argentina) con más ventas netas y qué parte del total son. | Must | PC-1 | OBJ-07 |
```

## RF-22

Actual:

```
| **RF-22** | Ranking de más vendidos (unidades, monto, ganancia real o estimada) y **rentabilidad neta**: ganancia menos la comisión de cobro de cada pago digital (RN-26). Incluye un **mapa de productos** del período (30 o 60 días) que clasifica cada producto como **Estrella**, **Gancho**, **Inmovilizado** o **A revisar** con reglas fijas, sin IA. | Must | PC-5 | OBJ-07 |
```

Propuesto:

```
| **RF-22** | Ranking de más vendidos (unidades, monto, ganancia real o estimada) y **rentabilidad neta**: ganancia menos la comisión de cobro de cada pago digital (RN-26). Incluye un **mapa de productos** del período (30 o 60 días) que clasifica cada producto como **Estrella**, **Gancho**, **Inmovilizado** o **A revisar** con reglas fijas, sin IA. La columna «Margen» del mapa muestra el margen sobre el costo, como la ficha del producto (vacío si alguna venta no tenía el costo cargado); las categorías se siguen calculando con el margen neto. | Must | PC-5 | OBJ-07 |
```

## 10.4

Actual:

```
1. El sistema escribe en una carpeta configurada el archivo completo de PLU (PLU, nombre, precio por kg, tipo) cada vez que cambia el PLU, el nombre, el precio por kg o el estado activo de un pesable. Un aumento masivo genera una sola exportación. El Dueño también puede exportarlo a mano («Exportar a la balanza»).
```

Propuesto:

```
1. El sistema escribe en una carpeta configurada el archivo completo de PLU (PLU, nombre, precio por kg, tipo) cada vez que cambia el PLU, el nombre, el precio por kg o el estado activo de un pesable. Un aumento masivo genera una sola exportación. El Dueño también puede exportarlo a mano («Exportar a la balanza»). La pantalla muestra el archivo, cuándo cambió por última vez la lista y cuántos productos tiene.
```
