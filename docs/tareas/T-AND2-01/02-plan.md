# Plan — T-AND2-01 Snapshot offline

Estado: **aprobado por delegación el 2026-12-30**. Sin migración y sin dependencias nuevas.

## Backend: una ruta por módulo, solo en la entrada de celulares
| Ruta | Quién | Qué trae |
| :--- | :--- | :--- |
| `GET /api/celular/copia/catalogo?desde=<cursor>` | con operador | `{cursor, completa, productos[], borrados[], rubros[], categorias[], proveedores[], control{productos, codigos, suma_precios_centavos}}` |
| `GET /api/celular/copia/ofertas` | con operador | Ofertas activas que no terminaron, con vigencia, días y productos |
| `GET /api/celular/copia/cuentas` | Dueño y Cajero | `{id, nombre, rubro_id, transferencia, qr, tarjeta}` |
| `GET /api/celular/copia/clientes` | Dueño y Cajero | `{id, nombre, queda_centavos}` (null = sin límite); lista vacía con el fiado apagado |

- Producto: `id, nombre, marca, tipo, categoria_id, proveedor_id, codigo_generico, plu, precio_centavos, costo_centavos, codigos[{codigo, unidades_por_pack, precio_pack_centavos}]`. `costo_centavos` solo al Dueño; `proveedor_id` y `proveedores`, al Dueño y al Encargado.
- Diferencia: `updated_at >= desde` en el producto o en uno de sus códigos. Los que ya no están activos van en `borrados`. El cursor es la hora del servidor menos 5 minutos: repetir un producto no cambia nada y evita perder el que se guardó a la vez.
- Un cursor vacío, inválido o posterior a la hora del servidor devuelve la copia entera.
- Las listas chicas van enteras cada vez; por diferencias van los productos, que son casi todo el peso.
- Todo se lee en una sola transacción de lectura (`EnLectura`).

## Celular
| Archivo | Qué hace |
| :--- | :--- |
| `lib/copia.ts` | Tipos, aplicar una diferencia, control, limpieza por rol, búsqueda, ficha y oferta de hoy. Puro |
| `lib/copiaIDB.ts` | IndexedDB (`pos-copia`): leer, escribir en una transacción, borrar |
| `stores/copia.svelte.ts` | Cola de operaciones, sincronización, de cuándo es, permiso de costos |
| `lib/catalogoConCopia.ts` | El mismo `Catalogo` de las pantallas: sin conexión contesta la copia |
| `lib/textoCopia.ts` | «Al día · datos de hace 2 min», «Sin conexión · datos de hoy 08:10», más de 24 h |
| `stores/celular.svelte.ts` | Entrar, salir, baja y vincular avisan a la copia; sincroniza al conectar, al volver a la app y cada 5 minutos con la app a la vista |
| `AppCelular.svelte`, `Franja`, `Productos`, `Ficha`, `FichaSimple`, `Escaner`, `Mas`, `QuienSos`, `PinDeNuevo` | Láminas 04g |
| `vistas/Datos.svelte` | «Datos en el celular» |

Reglas de la copia:
1. Se guarda entera o no se guarda: si falla una de las rutas, queda la anterior.
2. Una respuesta pedida por una persona no se guarda si ya entró otra.
3. Al entrar otra persona o salir el Dueño se borran del celular los costos en ese momento, y la próxima actualización es entera. Si la app se cortó antes, se borran al abrir.
4. La baja y una vinculación nueva borran la copia. Ningún otro error la borra.
5. El bloqueo de 15 minutos del Dueño no la borra: sin conexión se ve el costo (RF-95).

## Pruebas (primero)
| Prueba | Cubre |
| :--- | :--- |
| Go `cmd/server/celulares_copia_test.go` | RF-24: entera, diferencia, producto dado de baja, código quitado y movido, reloj atrasado, control. CP-105: el Cajero y el Encargado sin costos. Cuentas sin claves, clientes sin documento, fiado apagado, permisos |
| Vitest `copia.test.ts` | Aplicar, control, limpieza, búsqueda, oferta por fecha y día |
| Vitest `copia.svelte.test.ts` | Reglas 1 a 5, con un almacén de memoria |
| Vitest `textoCopia.test.ts`, `catalogoConCopia.test.ts` | Textos y 24 h; cuándo contesta la copia |
| Playwright `celular-copia.spec.ts` | *Acepta*: sin red se abre la app y se consulta; uno dado de baja desaparece; el costo del Dueño no queda para el Cajero |

## Revisores
alcance, datos, dinero, seguridad, caja, diseñador (lado a lado) y pruebas.
