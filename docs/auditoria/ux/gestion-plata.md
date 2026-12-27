# UX · Gestión de la plata, las facturas y el sistema

Fecha: 2026-12-26. Árbol: rama `frontend/desde-cero` con los cambios sin commitear.
Persona: el Dueño, sentado, con mouse y teclado.

**Cómo se hizo.** Aplicación propia en `127.0.0.1:7431`, compilada desde una copia fuera del repo, datos temporales y todo falso (Mercado Pago, ARCA, códigos, Drive, IA, impresora). Playwright a 1920×1080 y repaso a 1366×768. Las capturas están en `capturas/gestion-plata/` y las miré una por una. No abrí el lienzo. Al terminar cerré mi proceso y los puertos 7431 y 7432 quedaron libres.

**Con qué datos.** 17 ventas de un solo día (efectivo, transferencia, tarjeta a mano con lote, fiado), 4 clientes, 3 cuentas de cobro, 3 cobros de Mercado Pago sin venta, una factura rechazada, un cajero. Tres cosas a tener en cuenta al leer:
- No hay ventas de días anteriores: «ayer» y «semana pasada» salen vacíos.
- Bajé el tope de Consumidor Final a $20.000 en mi copia para poder generar una factura rechazada.
- Es una instalación recién hecha. Varios avisos que conté son de puesta en marcha y en un local ya configurado no estarían.

## 1. Veredicto

- **¿Es tosca?** Poco. Las tareas de todos los días (cobrar un fiado, controlar un lote, marcar un cobro, corregir una factura) salen en 3 a 5 clics y se entienden solas. Lo tosco está en la puesta en marcha: elegir el rubro de una cuenta, cargar el tope del Monotributo, hacer la primera copia.
- **¿Es redundante?** Sí, en los avisos. Lo mismo se dice en Hoy, en el menú, en la pestaña, en una tarjeta, en un cartel y en cada renglón. «Cobros para revisar» aparece cinco veces en una sola pantalla.
- **¿Estorba?** En Hoy, sí. La pregunta «qué tengo que hacer ahora» compite con 10 renglones con triángulo. De esos 10, uno era urgente de verdad.
- Hay **tres callejones** que conviene arreglar antes que nada: «Ver el turno» no muestra el turno, «Falta elegir el rubro» lleva a una pantalla donde el rubro no está, y «Hacer una copia ahora» contesta «andá a Copias de seguridad» estando ahí.
- Lo demás está bien armado: pantallas parejas, botón principal siempre en el mismo lugar, ventanas que dicen qué va a pasar, textos de almacén.

## 2. Las preguntas centrales

### 2.1 ¿Son siete pantallas o el mismo tema repartido?

En el menú hoy son **cuatro entradas**, no siete: Hoy, Cobros (3 pestañas), Facturas (2 pestañas) e Informes (7 pestañas). El «Panel de control» son las pestañas «Movimientos de caja», «Auditoría» y «Precios sin cambiar» de Informes.

| Pantalla | Qué muestra | Qué repite de otra |
|---|---|---|
| Hoy | Vendido, ganancia, cobrado sin efectivo, efectivo; avisos; semana; más vendido; pagos; reponer | Los avisos son un resumen de Cobros, Facturas, Copias, Facturación y Reposición. «Lo más vendido» es el de Informes › Ventas |
| Cobros › Cobros recibidos | Cobros de Mercado Pago sin venta; se decide cada uno | — (acá se trabaja) |
| Cobros › Conciliación del mes | Por CUIT: facturado, cobrado digital, sin facturar, tope. «Lo que no cierra». Por medio de pago | «Para revisar» es una copia de solo lectura de Cobros para revisar y de Facturas pendientes, con botones «Ir a…» |
| Cobros › Lotes de tarjeta | Lotes de tarjeta a mano por controlar | — |
| Facturas › Pendientes | Comprobantes trabados o rechazados; se corrige, descarta o destraba | La misma factura está en Hoy (dos veces), en Conciliación y en la caja |
| Informes › Ventas, Ganancia, Mapa, Mermas | Números por período | Vendido y ganancia de hoy están también en Hoy |
| Informes › Movimientos de caja, Auditoría, Precios sin cambiar | Control: cajón, cancelaciones, descuentos; quién hizo qué | «Precios sin cambiar» es también un filtro de Productos |

**Conclusión:** las pantallas hacen falta y cada una tiene su trabajo. Lo que sobra no son pantallas sino **copias del mismo aviso**. La plata «cobrada y sin facturar» se nombra en cinco lugares con cuatro textos distintos (ver 4.6). No juntaría pantallas; sacaría repeticiones.

### 2.2 Recorrido más corto para las tres preguntas diarias

| Pregunta | Hoy se contesta así | Clics | Qué falta |
|---|---|---|---|
| ¿Cuánto vendí y gané? | Hoy: las dos primeras tarjetas. Semana o mes: Informes › Ganancia y elegir el período | 1 (hoy) · 4 (mes) | Las tarjetas de Hoy no llevan a Informes |
| ¿Me falta facturar o revisar algo? | Hoy › «Hay que resolver» › «Ir a…» | 2 | Se pierde entre 6 avisos de puesta en marcha |
| ¿Me deben o debo plata? | «Debo»: Hoy › «Pagos de esta semana». «Me deben»: hay que ir a Clientes | 1 y 1 | «Te deben $52.300» no está en Hoy |

### 2.3 El menú lateral

Se encuentra casi todo donde uno lo buscaría. Tres cosas no:
- **Conciliación y Lotes de tarjeta** no están en el menú: son pestañas de «Cobros». Se encuentran al entrar, pero nadie busca «Lotes» bajo «Cobros» la primera vez.
- **Auditoría** está en Informes, como sexta pestaña de siete.
- **Ventas** (la lista de ventas, de donde sale la nota de crédito) no está en el menú ni en «Caja y turno»: en mi recorrido solo la abrí con `Alt+T`.

Los grupos se separan con una raya, sin título. Con 12 entradas alcanza.

### 2.4 Contadores y avisos a la vez

Lo que conté con mis datos, parado en Hoy (`01-hoy-1920.png`):

| Dónde | Cuántos | Urgentes de verdad |
|---|---|---|
| Hoy › «Hay que resolver» (rojo) | 4 | 1: la factura rechazada. «Cobros para revisar» es trabajo de todos los días. «Contraseña de las copias» es de una sola vez. «Factura trabada hace más de 24 h» es la misma factura, repetida, y tenía minutos |
| Hoy › «Para tener en cuenta» (ámbar) | 6 | 0. Cinco son de puesta en marcha (tope ×2, facturado afuera ×2, certificado) y uno es «8 productos para reponer» con el stock apagado |
| Menú | 2 (Cobros «3», Facturas «⚠») | — |
| Caja | 3 (cartel rojo «Ver los 3», «1 sin facturar», «3 nuevos») | — |
| Configuración | 2 («⚠ 1» en dos secciones) | — |

Son **10 renglones con triángulo en Hoy y 17 marcas en total** para **un** problema urgente. El rojo y el ámbar usan el mismo ícono y casi el mismo peso, así que el ojo no distingue lo urgente.

### 2.5 Configuración: ¿cómo piensa el Dueño o cómo está armado el sistema?

Las nueve secciones y sus nombres siguen al Dueño («Local y equipos», «Cuentas de cobro», «Copias de seguridad»). Adentro hay cinco lugares donde se nota el sistema:
- El **rubro de la factura** de una cuenta aparece solo al prender «Facturarlos solos» (ver 3.3).
- La **tabla de topes del Monotributo** se carga aparte del CUIT y a mano (ver 3.6).
- **«Punto de venta»** está en «Conexión con ARCA» y otra vez, editable, dentro de «Tope y proyección».
- **«Opciones y cuotas»** es un enlace de texto al pie de la lista de cuentas. Ahí viven la duración del QR, «Controlar lotes», el recargo por cuotas y cada cuánto se consultan los cobros.
- **«Fiado, precios y stock»** también tiene «Dónde se buscan los códigos nuevos» e «Impuestos de las compras».

## 3. Tareas

Conteo: clics o teclas desde la caja, sin contar lo que se escribe.

### 3.1 Llegar a la mañana y enterarse

```mermaid
flowchart LR
  A[Caja] -->|clic Hoy| B[Hoy]
  B --> C{¿Hay que resolver?}
  C -->|Ir a Facturas| D[Facturas]
  C -->|Ir a Cobros| E[Cobros]
  C -->|Ir a Copias| F[Config · Copias]
  B -->|Ver el turno| G[Caja vacía ⚠ callejón]
```

1 clic. Capturas: `01-hoy-1920.png`, `50-1366-hoy.png`, `10-hoy-ver-turno.png`.

- **Estorba.** Las cuatro tarjetas de arriba contestan bien «cómo vengo». Debajo, la columna de avisos ocupa más que todo lo demás. A 1366×768, «Para tener en cuenta» muestra dos avisos y medio de seis en un recuadro con barra propia de 237 px.
- **Tosco: «Ver el turno» no muestra el turno.** Lleva a la caja y no abre nada (`Hoy.svelte:485`, es un enlace a `#/`). El Dueño queda frente a un ticket vacío.
- **Redundante.** «8 productos para reponer» está tres veces: aviso, panel «Para reponer» y botón «Ver los 8 para reponer». Con el stock apagado, la columna «Quedan» es toda rayas.
- **Redundante.** La factura rechazada sale dos veces: «1 factura rechazada» y «Hay 1 factura trabada hace más de 24 h» (ya anotado como FLU-02; lo confirmo en pantalla).
- **Palabras.** «Lo arregla el Dueño en Configuración», «Las destraba el Dueño en Facturas pendientes»: le habla en tercera persona al Dueño, que es quien está mirando, y nombra una pantalla que en el menú se llama «Facturas» (`saludVista.ts:17-22`).
- **«Cómo viene la semana».** Dibuja dos días que todavía no llegaron («Lun», «Mar», con raya) bajo el texto «Los últimos días abiertos» (`hoyVista.ts:157`). Con un solo día de datos ya dice «El domingo no abrís».
- **Salta.** Al tocar «Ver» en «Efectivo en el cajón» la fila de tarjetas cambia de alto unos píxeles.

### 3.2 Cuánto se vendió y se ganó; qué productos convienen

```mermaid
flowchart LR
  A[Caja] -->|Informes| B[Ventas · Este mes]
  B -->|lista de período| C[Ayer / Esta semana / Mes pasado / Otro rango]
  B -->|pestaña Ganancia| D[Ganancia · mismo período]
  D -->|pestaña Mapa| E[Mapa · 30 o 60 días]
```

Mes: 1 clic. Otro período: +2. Ganancia: +1. Capturas: `01-informes-1920.png`, `11-informes-otro-rango.png`, `02-informes-mapa.png`.

- **Bien.** El período elegido en Ventas se mantiene al pasar a Ganancia. Las tablas se leen de una.
- **Estorba.** En Ganancia y en Mapa hay un cartel ámbar de cuatro renglones, uno por cuenta sin comisión cargada. En Ganancia va debajo de otro cartel («La ganancia es estimada»). Empujan la tabla 170 px.
- **Mapa de productos.** Los cuatro grupos tienen su rótulo en color («Liquidar o no reponer» en ámbar, «Decidir» en rojo) aunque estén en cero. Tres botones «Ver la tabla» abren grupos vacíos. La tarjeta «Plata parada» muestra una raya con «⚠ 0 productos».
- **Inconsistente.** Ventas, Ganancia y Mermas usan la lista de períodos; Mapa usa «30 días / 60 días»; Precios sin cambiar, «Más de N días».
- **Ventas a 1366.** «Por medio de pago» queda en un recuadro de 126 px con barra propia para cuatro renglones.

### 3.3 Cobros de Mercado Pago sin venta

```mermaid
flowchart TD
  A[Cobros] --> B{¿La cuenta tiene rubro?}
  B -->|no| C[Cartel: Falta elegir el rubro]
  C -->|Ir a Cuentas de cobro| D[Abre otra cuenta ⚠]
  D -->|clic en la cuenta| E[El rubro no se ve ⚠]
  E -->|prender Facturarlos solos| F[Aparece el rubro] --> G[Guardar] --> A
  B -->|sí| H[Facturar]
  H --> I[¿Facturar este cobro?]
  I --> J{¿Se parece a un pago anotado?}
  J -->|sí| K[Segunda ventana: Facturar igual]
  A -->|No es venta| L[Confirmar] --> A
```

Facturar: 3 clics (4 con la segunda ventana). No es venta: 3. Capturas: `01-cobros-recibidos-1920.png`, `20-cuentas-desde-cobros.png`, `30-cuenta-mp.png`, `34-cuenta-guardada.png`, `35-cobros-facturado.png`.

- **Callejón (lo más grave del área).** Sin rubro, el botón «Facturar» no existe y el cartel manda a «Cuentas de cobro». Ahí queda elegida la primera cuenta (Banco Nación), no la del cartel. En la cuenta correcta el rubro tampoco está: solo aparece al prender «Facturarlos solos» (`CuentaFicha.svelte:514-517`). Para facturar a mano hay que prender la facturación automática. Lo comprobé dos veces.
- **Redundante.** «3 para revisar» se lee en la pestaña, en la tarjeta, en un cartel ámbar, en el menú y en rojo en cada renglón. Confirmo FUX-04. El cartel (`CobrosRecibidos.svelte:443`) no agrega nada a la tarjeta.
- **Tosco.** La advertencia «Puede ser un pago que ya anotaste» llega después de haber confirmado «Facturar $3.500». Son dos ventanas seguidas para una decisión. Además comparó $3.500 con un pago de $3.050.
- **Bien.** «No es venta» se puede deshacer con «Volver a revisar» y la ventana lo dice.
- **Teclado.** Las flechas no recorren la tabla y Tab arranca por el menú. Con mouse no molesta.

### 3.4 Conciliar

```mermaid
flowchart LR
  A[Cobros] -->|pestaña Conciliación| B[Tarjetas por CUIT]
  B --> C[Lo que no cierra]
  C -->|Ir a Cobros| D[Cobros recibidos]
  C -->|Ir a Facturas| E[Facturas]
  B --> F[Por medio de pago]
  B -->|Descargar el paquete| G[ZIP para el contador]
```

2 clics. Capturas: `01-conciliacion-1920.png`, `50-1366-conciliacion.png`.

- **Bien.** La pregunta «¿coincide?» se contesta arriba: facturado, cobrado, sin facturar en rojo.
- **Tosco.** Desde acá no se resuelve nada: cada renglón de «Para revisar» manda a otra pantalla, que abre la lista entera y no ese cobro, y no hay vuelta salvo por el menú.
- **Estorba.** La columna «Negocio» corta el nombre («Almacén con certi…») con media pantalla libre.
- **Redundante.** «Tope anual · Falta cargar el tope» en cada tarjeta, además de Hoy y Configuración.

### 3.5 Controlar un lote de tarjeta

```mermaid
flowchart LR
  A[Cobros] -->|pestaña Lotes| B[Lista · primer lote elegido]
  B -->|clic en el campo| C[Total de la liquidación]
  C -->|Enter| D{¿Coincide?}
  D -->|sí| E[Controlado · sale de la lista]
  D -->|no| F[Faltan $500 · queda anotado]
  F -->|escribir por qué + Cerrar con diferencia| E
```

2 clics, 1 clic al campo, importe, Enter. Capturas: `01-lotes-tarjeta-1920.png`, `21-lotes-coincide.png`.

- **Bien.** Es la pantalla más limpia del área. Una frase explica qué hacer y que no mueve plata.
- **Tosco, menor.** El foco no cae en el campo del total al entrar ni al cambiar de lote.
- **Inconsistente.** La misma diferencia se escribe «-$500» en la tabla y «Faltan $500» en la ficha, a 30 cm una de otra. Confirmo FCON-15.

### 3.6 Facturas: trabada, rechazada, nota de crédito, sin factura, tope

```mermaid
flowchart TD
  A[Facturas] --> B[Pendientes · primera elegida]
  B -->|Corregir y reenviar| C[Ventana: documento, condición, motivo]
  C -->|Reenviar a ARCA| B
  B -->|Descartar la factura| D[Ventana: motivo] --> B
  A -->|pestaña| E[Ventas sin factura]
  F[Caja] -->|Alt+T| G[Ventas] -->|elegir venta| H[Nota de crédito]
  I[Config · Facturación y tope] -->|Cambiar los topes| J[Escribir categoría, tope y fecha]
  J --> K[Elegir categoría del CUIT] --> L[Guardar]
```

Corregir: 3 clics más los datos. Capturas: `01-facturacion-pendiente-1920.png`, `22-facturas-corregir.png`, `51-ventas.png`, `52-topes-ventana.png`.

- **Bien.** Con el Dueño ya verificado, «Corregir y reenviar» no pidió PIN aparte. FUX-01 no molesta al Dueño. La ventana trae el documento cargado y el foco en el número.
- **Redundante.** «Corregir y reenviar» está en el renglón y en el detalle del mismo comprobante. Confirmo FUX-09. El cartel «Hay 1 comprobante sin salir» repite la pestaña «Pendientes · 1».
- **Palabras: «sin factura» quiere decir cuatro cosas.** En la caja, «1 sin facturar» es la factura rechazada. En Facturas, «Ventas sin factura» estaba vacía. En Ventas, «Sin factura» son las 9 ventas en efectivo y fiado. En Conciliación, «Sin facturar $27.500» es plata digital. El Dueño no puede saber cuál es cuál.
- **Nota de crédito.** No se llega desde Facturas. Sale de Ventas (`Alt+T` en la caja), de un cobro facturado o de la cuenta del cliente. Desde la pantalla «Facturas» uno la buscaría ahí.
- **Tope del Monotributo.** Para ver cuánto falta hay que escribir a mano la categoría, el tope y la fecha, y después elegir la categoría del CUIT. La ventana «Cambiar los topes» abre con una raya suelta arriba y un campo «Categoría» de texto libre con una «E» de ejemplo. Mientras tanto, Hoy lo pide con cuatro avisos.
- **Detalle.** «Intentos: 0 · hoy 16:11» en una factura ya rechazada. Una frase de cuatro oraciones al pie.
- No vi el motivo del rechazo. El código lo muestra cuando ARCA lo manda (`FacturacionPendiente.svelte:448`); en mi corrida no vino.

### 3.7 Un cliente con fiado

```mermaid
flowchart LR
  A[Clientes] -->|clic en el cliente| B[Ficha: debe, límite, movimientos]
  B -->|Cobrar| C[Ventana: cuánto, con qué, qué se paga]
  C -->|Enter| D[Cobro registrado]
  D -->|Listo| B
  B -->|Corregir| E[Deuda inicial]
  A -->|pestaña Deudores| F[Por antigüedad · Vencidos · Pasaron el límite]
```

3 clics, importe, Enter, Enter. Capturas: `01-clientes-1920.png`, `40-cliente-ficha.png`, `40-cliente-cobrar-5000.png`, `40-deudores.png`.

- **Bien. Es el mejor flujo del área.** La ventana de cobro muestra qué deuda se paga, cuánto queda y el botón dice el importe. El foco cae en «Cuánto paga».
- **Redundante.** A «Deudores» se llega por la pestaña, por el filtro «Con deuda» y por el botón «Ver deudores», los tres a la vista a la vez.
- **Palabras.** La tarjeta «Para hacer hoy · 0 · nada vencido» no se entiende sola.
- **Estorba, menor.** «Debe $6.500 · al día» lleva ícono de información en azul en cada renglón.
- No pude ver vencidos: no hay forma de generar deuda vieja sin tocar la base.

### 3.8 Cajero, permisos y PIN

```mermaid
flowchart LR
  A[Config] -->|Usuarios y PIN| B[Lista]
  B -->|Usuario nuevo| C[Ventana: nombre, PIN, repetir] -->|Crear| B
  B -->|clic en el cajero| D[Permisos: 3 llaves] -->|Guardar los permisos| B
  B -->|Cambiar el PIN| E[Ventana o pantalla aparte]
```

Alta: 3 clics más los datos. Permisos: 1 a 3 llaves y Guardar. Captura: `50-1366-configuracion-usuarios.png`.

- **Bien.** Cada llave dice qué pasa apagada. La tabla «Igual para todos los cajeros» responde «qué puede hacer» sin abrir nada.
- **Inconsistente.** «Cambiar el PIN» del cajero abre una ventana; el del Dueño lleva a una pantalla aparte con «← Usuarios y PIN». Acá el botón de guardar está en el panel («Guardar los permisos de Ana»); en el resto de Configuración está arriba a la derecha.

### 3.9 Conectar Mercado Pago; cargar un CUIT

```mermaid
flowchart TD
  A[Config · Cuentas de cobro] -->|Cuenta nueva| B[Ventana: nombre, negocio, medios] -->|Agregar| C[Lista]
  C -->|elegirla a mano| D[Ficha]
  D -->|Conectar con Mercado Pago| E[Ventana: pegar la clave] --> D
  D --> F[Elegir caja del QR y terminal]
  D -->|Prender| G[Cobro con Mercado Pago · vale para todas]
  D -->|Guardar| H[Listo]
  I[Config · Facturación y tope] -->|Agregar un CUIT| J[Ventana: CUIT, razón social] --> K[Ficha]
  K -->|Cargar el certificado y la clave| L[Probar la conexión]
```

Mercado Pago: unos 9 clics en 2 ventanas. Capturas: `30-cuenta-mp.png`, `30-cuenta-nueva.png`, `30-cuenta-conectar-mp.png`, `31-cuit-sin-cert.png`.

- **Paso que el sistema podría hacer solo.** La ventana de alta dice «Después de agregarla, elegila en la lista para conectarla». Podría quedar elegida.
- **Tosco.** «La caja todavía cobra a mano · Prender» es una llave de todo el sistema metida en la ficha de una cuenta. No se ve dónde se apaga.
- **Bien.** La ventana de la clave dice dónde encontrarla en Mercado Pago. «Sin elegir» en caja y terminal es claro.
- **Facturación y tope es la pantalla más larga del área.** La ficha del CUIT mide 1.451 px en un recuadro de 692 a 1366×768, con 13 renglones «Cargar» de «Facturado afuera» al fondo.
- No subí un certificado ni probé la conexión.

### 3.10 Impresora, local, teclas, fiado, redondeo

```mermaid
flowchart LR
  A[Config] --> B[Local y equipos: local, impresora, cajón, balanza]
  A --> C[Caja y teclas: teclas, más usados, búsqueda, aviso de retiro]
  A --> D[Fiado, precios y stock: fiado, redondeo, stock, códigos, impuestos]
  B & C & D -->|Guardar, arriba a la derecha| E[Guardado]
```

2 clics por sección. Capturas: `01-configuracion-1920.png`, `03-config-caja-y-teclas.png`, `03-config-fiado.png`.

- **Bien.** «Así sale el ticket» al lado de los datos. Opciones en palabras («Conector 2 (el más común)»).
- **Tosco.** «Guardar» está arriba a la derecha, lejos de lo que se cambia, y apagado con borde punteado parece otra cosa. En Copias, Usuarios y Diagnóstico desaparece.
- **Jerga.** «Carpeta donde se guarda: /var/lib/pos/balanza» y «plu.csv».
- **Detalle.** En la muestra del ticket el importe cae al renglón de abajo.
- No guardé cambios en estas secciones.

### 3.11 Copias de seguridad y diagnóstico

```mermaid
flowchart TD
  A[Config · Copias de seguridad] -->|Hacer una copia ahora| B{¿Hay contraseña?}
  B -->|no| C[Cartel rojo: cargala en Config, Copias ⚠ ya está ahí]
  B -->|sí| D[Copia hecha]
  A -->|Cargar contraseña| E[Ventana]
  A -->|Conectar con Google Drive| F[Código y espera]
  G[Config · Diagnóstico] --> H[Lector, teclas, ticket largo, Cómo está todo]
```

Capturas: `33-backup-copia-ahora.png`, `03-config-diagnostico.png`.

- **Callejón.** «Hacer una copia ahora» sin contraseña contesta «Primero cargá la contraseña de las copias en Configuración, Copias de seguridad», y el Dueño está en esa pantalla (`backups/adaptadores/http/rutas.go:275`).
- **Grita de más.** Con la contraseña sin cargar hay **seis** carteles a la vez: el rojo de arriba, tres renglones rojos idénticos en la tabla, el rojo del panel y uno ámbar. Más el rojo de Drive. La acción que lo arregla, «Cargar contraseña», es un botón blanco.
- **Jerarquía al revés.** «Conectar con Google Drive» es el botón azul; lo que traba todo es la contraseña.
- **Diagnóstico.** «Cómo está todo» es lo que el Dueño le lee al técnico y queda cuarto, debajo de tres pruebas.
- No cargué la contraseña ni conecté Drive.

### 3.12 Preguntarle al asistente

```mermaid
flowchart LR
  A[Asistente] -->|escribir + Enter| B[Respuesta + Ver los datos]
  A -->|tocar un ejemplo| C[Llena el campo] -->|Preguntar| B
```

1 clic, texto, Enter. Captura: `41-asistente-pregunta.png`.

- **Bien.** El foco cae en el campo. El cupo y «solo lee y arma borradores» están a la vista.
- **Tosco, menor.** Tocar un ejemplo de «Para probar» no pregunta: llena el campo y hay que tocar «Preguntar».
- La respuesta es la del adaptador falso; no puedo juzgar el contenido.

### 3.13 Buscar quién hizo qué

```mermaid
flowchart LR
  A[Informes] -->|pestaña Auditoría| B[Tabla · últimos 7 días]
  B --> C[Buscar en el detalle / acción / usuario / período]
```

2 clics y un filtro. Capturas: `42-auditoria.png`, `42-auditoria-filtrada.png`.

- **Bien.** Los filtros alcanzan y las acciones están en castellano.
- **Jerga en la columna «Detalle».** «dispositivo_emparejado · reemparejado», «ia_clave · cargada», «Accion: no_es_venta · Cobro recibido: 2 · Desde: Recibido · Hacia: NoEsVenta». Los renglones de lotes sí están bien escritos.
- **Recordación.** La lista de acciones tiene más de 60 opciones.
- Clic en un renglón no abre nada; no hace falta.

## 4. Evaluación heurística

Gravedad 0 a 4 (Nielsen). Capturas en `capturas/gestion-plata/`.

| # | Pantalla | Heurística | Problema | Grav. | Captura | Qué haría |
|---|---|---|---|---|---|---|
| 4.1 | Cobros › cuenta | 3 Control · 6 Reconocer | «Falta elegir el rubro» lleva a otra cuenta y el rubro solo aparece con «Facturarlos solos» prendido | 3 | `20-cuentas-desde-cobros`, `30-cuenta-mp` | Mostrar siempre el rubro en la ficha y abrir la cuenta del cartel |
| 4.2 | Hoy | 8 Minimalista | 10 avisos con el mismo triángulo; 1 urgente | 3 | `01-hoy-1920`, `50-1366-hoy` | Puesta en marcha aparte y sin triángulo; un renglón por tema |
| 4.3 | Hoy | 1 Estado · 2 Lenguaje | «Ver el turno» lleva a la caja vacía | 3 | `10-hoy-ver-turno` | Abrir «Cómo va el turno» o llamarlo «Ir a la caja» |
| 4.4 | Copias | 9 Errores | «Hacer una copia ahora» manda a la pantalla donde ya está | 3 | `33-backup-copia-ahora` | Abrir directamente «Cargar contraseña» |
| 4.5 | Copias | 8 Minimalista | Seis carteles para una falta | 2 | `33-backup-copia-ahora` | Un cartel con el botón adentro |
| 4.6 | Caja, Facturas, Ventas, Conciliación | 2 Lenguaje · 4 Consistencia | «Sin factura / sin facturar» con cuatro sentidos | 3 | `10-hoy-ver-turno`, `51-ventas`, `01-conciliacion-1920` | Una palabra para cada cosa (ver 5) |
| 4.7 | Hoy | 1 Estado | La misma factura en dos avisos; «más de 24 h» con minutos | 2 | `01-hoy-1920` | Un solo aviso (FLU-02) |
| 4.8 | Cobros | 8 Minimalista | «Para revisar» cinco veces | 2 | `01-cobros-recibidos-1920` | Sacar el cartel ámbar |
| 4.9 | Cobros › Facturar | 5 Prevención | La duda de duplicado llega después de confirmar | 2 | `35-cobros-facturado` | Mostrar la duda en la primera ventana |
| 4.10 | Config › Facturación | 7 Eficiencia · 6 Reconocer | El tope se escribe a mano en una ventana aparte del CUIT | 2 | `52-topes-ventana`, `50-1366-configuracion-facturacion` | Categoría como lista; tope junto a la categoría del CUIT |
| 4.11 | Facturas | 6 Reconocer | La nota de crédito no se alcanza desde Facturas | 2 | `01-facturacion-pendiente-1920` | Un botón «Ventas» en Facturas |
| 4.12 | Hoy | 2 Lenguaje | «Lo arregla el Dueño…», «Facturas pendientes» | 2 | `01-hoy-1920` | Hablarle de vos y usar el nombre del menú |
| 4.13 | Informes › Auditoría | 2 Lenguaje | Claves internas en «Detalle» | 2 | `42-auditoria` | Traducir las que faltan |
| 4.14 | Informes › Ganancia, Mapa | 8 Minimalista | Cartel de 4 renglones por comisiones sin cargar | 2 | `11-informes-otro-rango`, `02-informes-mapa` | Un renglón: «4 comisiones sin cargar» |
| 4.15 | Informes › Mapa | 8 Minimalista | Rojo y ámbar en grupos vacíos; «Ver la tabla» de nada | 1 | `02-informes-mapa` | Sin color ni botón con 0 |
| 4.16 | Hoy | 1 Estado | Días futuros en «Los últimos días abiertos» | 1 | `01-hoy-1920` | No dibujar los que no llegaron |
| 4.17 | Hoy | 8 Minimalista | «Para reponer» tres veces y con rayas | 2 | `01-hoy-1920` | Con stock apagado, no mostrarlo |
| 4.18 | Conciliación | 3 Control | «Ir a…» sin vuelta y sin elegir el renglón | 2 | `01-conciliacion-1920` | Abrir ese cobro o esa factura |
| 4.19 | Conciliación | Legibilidad | «Negocio» cortado con lugar de sobra | 1 | `01-conciliacion-1920` | Dejarle el ancho |
| 4.20 | Lotes | 4 Consistencia | «-$500» y «Faltan $500» | 1 | `21-lotes-coincide` | Palabras en los dos |
| 4.21 | Lotes | 7 Eficiencia | Foco fuera del campo | 1 | `01-lotes-tarjeta-1920` | Foco en el total |
| 4.22 | Facturas | 8 Minimalista | Botón repetido en renglón y detalle; cartel que repite la pestaña | 1 | `01-facturacion-pendiente-1920` | Dejar el del detalle |
| 4.23 | Clientes | 8 Minimalista | Tres caminos a Deudores a la vista | 1 | `01-clientes-1920` | Sacar «Ver deudores» |
| 4.24 | Config › Cuentas | 7 Eficiencia | Hay que elegir a mano la cuenta recién creada | 2 | `30-cuenta-nueva` | Dejarla elegida |
| 4.25 | Config › Cuentas | 6 Reconocer | «Opciones y cuotas» como enlace al pie | 2 | `30-cuenta-mp` | Botón, o sección propia |
| 4.26 | Config | 4 Consistencia | «Guardar» arriba, lejos, y a veces no está | 2 | `01-configuracion-1920` | Guardar al pie del panel que cambió |
| 4.27 | Config › Usuarios | 4 Consistencia | PIN del cajero en ventana, PIN del Dueño en pantalla aparte | 1 | `50-1366-configuracion-usuarios` | Los dos en ventana |
| 4.28 | Config › Local | 2 Lenguaje | Ruta de carpeta y «plu.csv» | 1 | `01-configuracion-1920` | «Carpeta de la balanza» |
| 4.29 | Asistente | 7 Eficiencia | El ejemplo no pregunta | 1 | `41-asistente-pregunta` | Que pregunte al tocarlo |
| 4.30 | Menú | 6 Reconocer | Lotes, Conciliación y Auditoría solo como pestañas; Ventas solo por tecla | 2 | `01-hoy-1920` | Ver 5, ítem 12 |
| 4.31 | Todas | 3 Control | Dos `Esc` seguidos sacan de la pantalla y llevan a la caja | 1 | — | Dejarlo; es coherente |

## 5. Qué sacaría, qué juntaría, qué movería

Ordenado por lo que más alivia con el cambio más chico.

| # | Dónde | Antes → después | Esf. | Riesgo |
|---|---|---|---|---|
| 1 | `frontend/src/views/Hoy.svelte:485` | «Ver el turno» lleva a la caja vacía → abre «Cómo va el turno», o se llama «Ir a la caja» | S | Bajo |
| 2 | `frontend/src/components/configuracion/CuentaFicha.svelte:514-517` y `views/CobrosRecibidos.svelte:427` | El rubro aparece solo con «Facturarlos solos» → se ve siempre; el cartel abre la cuenta que nombra | S | Medio: el guardado valida rubro con la llave (`:266`) y hay specs de la ficha |
| 3 | `backend/internal/backups/adaptadores/http/rutas.go:275` y pantalla de Copias | Cartel que manda a la misma pantalla → el botón abre «Cargar contraseña» | S | Bajo |
| 4 | `frontend/src/views/Hoy.svelte:534-544` | Seis avisos de puesta en marcha con triángulo → un renglón «Faltan 5 cosas de la puesta en marcha», sin triángulo | M | Medio: specs de Hoy cuentan avisos |
| 5 | `backend/internal/contabilidad/dominio/salud.go` (FLU-02) | Dos avisos por la misma factura → uno | S | Bajo |
| 6 | `frontend/src/views/CobrosRecibidos.svelte:443` | Cartel «N cobros para revisar» → se saca; queda la tarjeta | S | Bajo |
| 7 | `frontend/src/components/IndicadorFacturacion.svelte:20`, `views/FacturacionPendiente.svelte:126` | «1 sin facturar» en la caja → «1 factura trabada»; «Ventas sin factura» → decir cuáles | S | Bajo: cambian textos de specs |
| 8 | `frontend/src/lib/saludVista.ts:17-22` | «Lo arregla el Dueño…» → «Cargala en Copias de seguridad»; «Facturas pendientes» → «Facturas» | S | Bajo |
| 9 | Pantalla de Copias (`components/configuracion/FraseBackup.svelte`, `BackupDrive.svelte`) | Seis carteles → uno, con «Cargar contraseña» como botón azul | S | Bajo |
| 10 | `frontend/src/views/Hoy.svelte:623` | «Para reponer» con rayas → no se muestra con el stock apagado | S | Bajo |
| 11 | `backend/internal/pos/dominio/rentabilidad.go:244` y carteles de Ganancia y Mapa | Cuatro renglones → «4 comisiones sin cargar · Cargar comisiones» | S | Bajo |
| 12 | `frontend/src/views/FacturacionPendiente.svelte` (encabezado) | Sin camino a la nota de crédito → botón «Ventas» que abre la lista | S | Bajo |
| 13 | `frontend/src/components/cobros/FacturarCobro.svelte:103` y `views/CobrosRecibidos.svelte:522` | Dos ventanas seguidas → la duda va en la primera | M | Medio: la duda la contesta el backend con 409 |
| 14 | `frontend/src/components/configuracion/TopesCategoria.svelte:142` | «Categoría» de texto con una «E» → lista A–K; sacar la raya de arriba | S | Bajo |
| 15 | `frontend/src/components/configuracion/CuitFicha.svelte:302` | «Punto de venta» dentro de «Tope y proyección» → junto al de «Conexión con ARCA» | S | Bajo |
| 16 | `frontend/src/lib/auditoriaVista.ts` | Claves internas en «Detalle» → traducir emparejado, clave de IA y cobros recibidos | S | Bajo |
| 17 | `frontend/src/lib/rentabilidad.ts:221` y Mapa | Color y «Ver la tabla» en grupos vacíos → gris y sin botón | S | Bajo |
| 18 | `frontend/src/lib/hoyVista.ts:157` | Días futuros en la semana → solo los que pasaron y hoy | S | Bajo: hay test del armado |
| 19 | `frontend/src/views/LotesTarjeta.svelte` | «-$500» en la tabla → «Faltan $500»; foco en el total | S | Bajo |
| 20 | `frontend/src/views/Conciliacion.svelte:263` | «Ir a Cobros» abre la lista → abre ese cobro; «Negocio» sin cortar | M | Bajo |
| 21 | `frontend/src/components/clientes/ResumenClientesPanel.svelte:31` | Botón «Ver deudores» → se saca; «Para hacer hoy» → «Vencidos hoy» | S | Bajo |
| 22 | `frontend/src/views/Hoy.svelte` (tarjetas) | «Te deben» no está en Hoy → sumarlo como dato en una tarjeta existente | M | Medio: es una decisión del Dueño |
| 23 | Alta de cuenta de cobro (`components/configuracion/CuentasCobro.svelte`) | «Elegila en la lista» → queda elegida sola | S | Bajo |
| 24 | `frontend/src/views/Asistente.svelte:317` | El ejemplo llena el campo → pregunta | S | Bajo |

Los ítems 4, 13 y 22 cambian lo que el Dueño aprobó en su diseño: van como propuesta, no como arreglo.

## 6. Lo que está bien y no hay que tocar

- **Cobrar a un cliente.** La ventana muestra qué se paga, qué queda y el importe en el botón.
- **Lotes de tarjeta.** Una lista, una ficha, un campo, una frase que explica.
- **El armado general.** Título y pestañas arriba, tarjetas de números, lista a la izquierda y ficha a la derecha, botón principal azul abajo a la derecha. Se repite igual en todas las pantallas.
- **Las ventanas de confirmación** dicen qué va a pasar y si se puede deshacer.
- **El PIN una sola vez.** En todo el recorrido no me lo pidió de nuevo.
- **Informes.** El período se mantiene entre pestañas; «Otro rango» abre al lado sin tapar la tabla.
- **Usuarios.** La tabla «Igual para todos los cajeros» y las llaves con su consecuencia escrita.
- **Los nombres del menú y de las secciones de Configuración.**
- **A 1366×768 no hay desborde horizontal** en ninguna de las 15 pantallas que repasé.

## 7. Hallazgos de las auditorías de código, vistos en pantalla

| Hallazgo | En pantalla |
|---|---|
| FUX-01 PIN aparte en «Corregir y reenviar» | Al Dueño no le molesta: no lo pidió. No probé con Cajero |
| FUX-02 dos «Ver» en «Efectivo en el cajón» | Confirmo, y es peor: «Ver el turno» no muestra el turno |
| FUX-04 «para revisar» cinco veces | Confirmo |
| FUX-05 «para reponer» y «pagos» dos veces en Hoy | Confirmo «reponer» (tres veces). «Pagos» no molestó: estaba vacío |
| FUX-06 «cobrada sin facturar» en tres pantallas | Confirmo, y son cinco lugares con cuatro textos |
| FUX-09 botón repetido en Facturas | Confirmo; molesta poco |
| FUX-14 facturación automática desde dos lugares | La vi en los dos («Pausar» en Cobros y la llave en la cuenta). No molesta: son momentos distintos |
| FUX-17 importe tres veces en «¿Facturar este cobro?» | Se ve, pero no molesta: es una ventana de plata |
| FUX-21 título y primera pestaña iguales | Se ve («Clientes / Clientes · 4»). No molesta |
| FUX-24 cupo del asistente en dos pantallas | No molesta |
| FCON-15 diferencia con signo o con palabras | Confirmo, en la misma pantalla |
| FCON-10 «Volver», «Cancelar», «Cerrar» | En mi área casi todo dice «Volver». No molesta |
| FLU-02 «trabada hace más de 24 h» | Confirmo |
| FLU-06 no se ve el modo de ARCA | A mí «Modo prueba» me salió en el texto de la pantalla; no lo verifiqué en la captura con certificado por vencer |

## 8. Lo que no pude recorrer

- **Días anteriores:** ayer, semana y mes pasado con datos; comparaciones; clientes vencidos.
- **Nota de crédito** de punta a punta: abrí Ventas pero no llegué a la ventana.
- **Cargar un certificado** de ARCA y «Probar la conexión».
- **Conectar Google Drive**, cargar la contraseña y hacer una copia real.
- **Cargar el tope** hasta ver la proyección.
- **Guardar** en Local, Caja y teclas y Fiado; cambiar el PIN; crear el usuario hasta el final.
- **Corregir la deuda inicial** y anular un cobro de cuenta.
- **Factura trabada** (sin respuesta de ARCA) y destrabar; solo vi la rechazada.
- **El Cajero** mirando estas pantallas.
- **Teclado solo:** probé foco, Enter y Esc en las ventanas; no recorrí cada pantalla con Tab.
- **Mermas, Movimientos de caja y Precios sin cambiar:** solo las miré.

Nota: en mi copia quedó «Facturarlos solos» prendido en una cuenta al probar el rubro; las capturas `35-…` y `36-…` muestran ese estado.
