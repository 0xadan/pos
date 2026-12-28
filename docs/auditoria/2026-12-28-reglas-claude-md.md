# Adónde fue cada regla de CLAUDE.md

Tanda 1 de la documentación (2026-12-28). Cada renglón se movió tal cual, sin cambiar palabras; en `CLAUDE.md` quedó
además una línea corta de las reglas de plata, idempotencia, PIN y secretos. El texto viejo: `git show 9eade3a6:CLAUDE.md`.

## Stack (versiones fijas)

| Regla | Ahora está en |
| :--- | :--- |
| Las versiones exactas se anotan acá | `dependencias.md` |
| Backend: | `dependencias.md` |
| HTTP | `dependencias.md` |
| SQLite | `base-de-datos.md` |
| Migraciones | `base-de-datos.md` |
| Logs | `seguridad.md` |
| Cripto | `seguridad.md` |
| Terminal | `seguridad.md` |
| WebSocket | `dependencias.md` |
| Códigos de barras | `consultas-externas.md` |
| Fotos de internet | `consultas-externas.md` |
| Cuentas de cobro con Mercado Pago | `cobros.md` |
| Cobro con QR | `cobros.md` |
| Cobro con tarjeta en Mercado Pago Point | `cobros.md` |
| Transferencias automáticas al CVU | `cobros.md` |
| Cobros recibidos sin venta | `cobros.md` |
| ARCA, autenticación WSAA | `arca.md` |
| ARCA, WSFEv1 | `arca.md` |
| Rentabilidad neta y mapa de productos | `dinero.md` |
| Backup a Google Drive | `instalacion.md` |
| Asistente IA de consultas | `consultas-externas.md` |
| Carteles PDF | `impresion.md` |
| Listas de corredores con IA | `consultas-externas.md` |
| Frontend: | `pantalla.md` |
| Versiones exactas | `dependencias.md` |
| Tauri | `dependencias.md` |
| El build de Vite va embebido en el binario | `pantalla.md` |
| Comunicación: | `pantalla.md` |

## Comandos

| Regla | Ahora está en |
| :--- | :--- |
| `make dev` | `pruebas.md` |
| `make test` | `pruebas.md` |
| `make test-frontend` | `pruebas.md` |
| `make test-e2e` | `pruebas.md` |
| Auditoría de dependencias | `pruebas.md` |
| Pantallas: primero el diseño, después el código. | `pantalla.md` |
| Antes de la primera prueba del frontend | `pruebas.md` |

## Arquitectura (hexagonal)

| Regla | Ahora está en |
| :--- | :--- |
| Los efectos posteriores a confirmar una venta | `base-de-datos.md` |
| Hay cuatro máquinas de estados explícitas | `base-de-datos.md` |
| Los modos de teclado y la detección del lector viven en el frontend | `pantalla.md` |

## Reglas que no se rompen

| Regla | Ahora está en |
| :--- | :--- |
| Dinero en centavos `int64` | `dinero.md` |
| Grupos de precio | `dinero.md` |
| Una factura por cada pago digital | `arca.md` |
| Validaciones fiscales al abrir el cobro | `arca.md` |
| Idempotencia | `cobros.md` |
| ARCA | `arca.md` |
| Mercado Pago | `cobros.md` |
| Terminales | `cobros.md` |
| Cobro de cuenta | `cobros.md` |
| Cobro de cuenta con QR | `cobros.md` |
| Devolución | `cobros.md` |
| Corrección de la deuda inicial | `cobros.md` |
| Anulación de un cobro de cuenta | `cobros.md` |
| Devolución de un tramo de cobro mixto | `cobros.md` |
| Nunca reintentar un cobro a ciegas. | `cobros.md` |
| Un pago externo, una venta | `cobros.md` |
| ARCA | `arca.md` |
| Emisión ARCA | `arca.md` |
| Facturación por pago | `arca.md` |
| Facturación de cobros recibidos | `arca.md` |
| Tope del Monotributo | `arca.md` |
| Nota de Crédito | `arca.md` |
| Receptor, rubros y tope | `arca.md` |
| Pruebas automáticas | `pruebas.md` |
| Secretos | `seguridad.md` |
| Actualizaciones firmadas | `instalacion.md` |
| Copias locales | `instalacion.md` |
| Auditoría | `seguridad.md` |
| Cierre Z | `cobros.md` |
| Teclado | `pantalla.md` |
| en Escaneo y Búsqueda, se agrega al ticket; | `pantalla.md` |
| en un modal con campo de código | `pantalla.md` |
| en el modal de cobro, el recuadro de pesable y los demás modales, se ignora con sonido… | `pantalla.md` |
| Interfaz gráfica | `pantalla.md` |
| Red | `consultas-externas.md` |
| Las consultas externas son las fuentes de códigos por EAN, que envían solo el código | `consultas-externas.md` |
| En caja las consultas salen cada 2 s por cuenta solo mientras esa cuenta tiene un… | `consultas-externas.md` |
| ARCA | `consultas-externas.md` |
| WSFEv1 | `consultas-externas.md` |
| Google Drive | `consultas-externas.md` |
| El access token de Drive y el de WSFEv1 viajan en el encabezado de autorización | `consultas-externas.md` |
| Gemini | `consultas-externas.md` |
| Gemini | `consultas-externas.md` |
| Gemini recibe títulos, productos, precios de venta y vigencia de las ofertas elegidas… | `consultas-externas.md` |
| Gemini recibe los nombres de los productos de una idea de combo o venta cruzada solo… | `consultas-externas.md` |
| Gemini recibe, al armar una oferta desde una idea de combo | `consultas-externas.md` |
| Gemini recibe nombre y marca de los productos | `consultas-externas.md` |
| Gemini también recibe la foto de una boleta solo con la acción explícita «Leer boleta» | `consultas-externas.md` |
| Gemini también recibe la foto de una boleta cuando el Dueño la adjunta al asistente y… | `consultas-externas.md` |
| Gemini también recibe el PDF o la foto de una lista de corredor solo con la acción… | `consultas-externas.md` |
| El subcomando `pos-server homologacion` | `consultas-externas.md` |

## Hardware

| Regla | Ahora está en |
| :--- | :--- |
| Impresora Epson TM-T20II por USB | `impresion.md` |
| Ancho y pin del cajón en `config/impresora.json` | `impresion.md` |
| Ventana corta ante falla | `impresion.md` |
| Prueba de hardware | `impresion.md` |
| Diagnóstico de la PC | `instalacion.md` |
| Factura impresa | `impresion.md` |
| QR de la factura con `GS | `impresion.md` |
| En desarrollo, `FakeImpresora` escribe los bytes a… | `impresion.md` |
| Etiquetas de góndola | `impresion.md` |
| Balanza | `impresion.md` |

## Pruebas

| Regla | Ahora está en |
| :--- | :--- |
| Go | `pruebas.md` |
| Frontend | `pruebas.md` |
| Cada requisito que se cierra tiene al menos una prueba que cita su ID | `pruebas.md` |
| Datos de prueba de StarPOS en `testdata/starpos/` | `pruebas.md` |

## Convenciones

| Regla | Ahora está en |
| :--- | :--- |
| IDs | `base-de-datos.md` |
| Fechas | `base-de-datos.md` |
| Configuración | `instalacion.md` |
| Migraciones SQL numeradas en `backend/migrations/`; nunca editar una migración ya… | `base-de-datos.md` |
| Mensajes al usuario en español rioplatense, cortos y sin jerga técnica. | `pantalla.md` |

## Lo que quedó entero en CLAUDE.md

Documentos que mandan, tabla «Skills por área», módulos y puertos, offline primero, nombres en español, commits y definición de terminado.

## Lo que es nuevo

- Leer `docs/sistema/README.md` antes de tocar código y actualizar `docs/sistema/` en el mismo commit.
- Editar el código con Edit o Write, para que se carguen las reglas del tema.
