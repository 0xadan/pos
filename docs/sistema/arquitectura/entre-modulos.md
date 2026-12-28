# Entre módulos

Cómo un módulo usa datos o funciones de otro, y qué está prohibido. Leelo cuando un cambio necesite algo
que vive en otra carpeta de `backend/internal/`. Si el cambio queda adentro de un módulo, no hace falta.
La lista de módulos está en [Arquitectura](../arquitectura.md).

## Las cinco formas

### 1. Un adaptador cruzado (la habitual)

El módulo que necesita algo declara un puerto (una interfaz) en su `servicio/`, con sus propios tipos. La
conexión se escribe en una carpeta de `<módulo>/adaptadores/`, que es la que conoce a los dos. Casi siempre
lleva el nombre del otro módulo; a veces, lo que hace: `impresora` (usa `hardware`), `integrados` y
`transferencias` (de `contabilidad` a `pagos`), `ventas` (de `ofertas` a `pos`), `cobrocc` (de `hardware` a
`contabilidad`) y `herramientas` (el asistente de IA).

```mermaid
flowchart LR
  A[pos/servicio] -- declara --> P([puerto])
  X[pos/adaptadores/catalogo] -- lo cumple --> P
  X -- llama --> B[catalogo/servicio]
```

Así `pos/servicio` se prueba con un falso y no se entera si el catálogo cambia por dentro. Estos son los
que hay hoy:

| Módulo | Usa a |
| :--- | :--- |
| `pos` | `catalogo`, `contabilidad`, `fiscal`, `ofertas`, `pagos`, `hardware` |
| `contabilidad` | `pagos`, `hardware` |
| `catalogo` | `ofertas`, `hardware` |
| `ofertas` | `catalogo`, `pos` |
| `hardware` | `contabilidad`, `fiscal`, `pos` |
| `compras_ia` | `catalogo`, `contabilidad`, `ofertas`, `pagos`, `pos` |
| `pagos`, `fiscal`, `backups` | ninguno; los demás los usan a ellos o se conectan en `run` |

Hay una excepción: el dominio y el servicio de `compras_ia` importan directo el dominio de `catalogo`.

`pos`, `contabilidad` y `catalogo` usan de `hardware` solo el dominio: el armado del texto que se imprime.
Al revés, `hardware` les pide a ellos los datos de cada impreso. No es un ciclo para Go, porque
son paquetes distintos, pero explica por qué un cambio en un ticket suele tocar dos módulos.

### 2. Una función conectada al arrancar

Cuando importar al otro está prohibido o es demasiado para una sola llamada, el servicio recibe una
función por un método `Con…` y `run` (`backend/cmd/server/main.go`) la conecta. Muchas corren **dentro de la
transacción del que llama**, y por eso reciben la transacción como parámetro. El Cierre Z (el cierre del turno
de caja) es el mejor ejemplo: en una sola transacción le pide a `pagos` las facturas de los cobros recibidos y a `pos` que
cancele los tickets en espera, y `contabilidad` no importa a `pos`.

### 3. Un evento del outbox

Para lo que pasa después y no puede frenar al que lo pide. El que publica y el que maneja no se conocen:
`pos` publica `VentaFacturacionPedida` y `fiscal` la maneja. Comparten el nombre del evento y los nombres de
sus campos. El nombre lo controla `contratos_test.go` y los campos, `contratos_campos_test.go`, los dos en
`backend/cmd/server/`. Ver [Trabajo en segundo plano](segundo-plano.md).

### 4. SQL sobre una tabla ajena

La base es una sola y nada impide técnicamente leer la tabla de otro. Está permitido solo lo que figura en
una lista, en `backend/internal/cruces_tablas_test.go`: `lecturasPermitidas` y `escriturasPermitidas`. Leer
una tabla ajena se usa en informes y controles que cruzan muchos datos. Escribirla es la excepción:
se controla por archivo y por cantidad de sentencias, y algunas están marcadas como deuda a sacar.

El dueño de cada tabla está en [`generado/tablas.md`](../generado/tablas.md).

### 5. Lo común, en `shared`

Dinero, base, outbox, sesión, auditoría. `shared` no importa a ningún módulo, así que cualquiera lo puede
importar. Tiene unas pocas lecturas por SQL sobre tablas de otros (la auditoría y el primer uso), anotadas en
`lecturasPermitidas`. No sumes más: lo que necesita saber de ventas o de productos va en un módulo.

## Cuál elegir

- Necesito el resultado ya, y puedo importar al otro: adaptador cruzado.
- Necesito que se guarde junto con lo mío, o no lo puedo importar: función con la transacción.
- Puede pasar después, o sale a la red: evento.
- Es un informe que junta tablas de varios: SQL de lectura, sumando el renglón a la lista.

## Qué está prohibido y quién lo controla

Dos pruebas en `backend/internal/`. Fallan con un mensaje que dice qué hacer.

**`modulos_test.go`, los imports:**

- El dominio no importa base, red ni adaptadores. El servicio no importa `net/http` ni sus adaptadores.
- Nadie importa `compras_ia`: la caja tiene que andar sin la IA.
- `pagos` no importa `pos`, y `pos/dominio` y `pos/servicio` no importan `pagos`: solo se unen en
  `pos/adaptadores/pagos`.
- `pagos/dominio` y `pagos/servicio` no importan `catalogo` ni `contabilidad`; `pos/dominio` y `pos/servicio`,
  tampoco.
- `catalogo` y `contabilidad` no importan `pos`. `contabilidad` no importa `catalogo`.
- En `fiscal`, `ofertas`, `hardware` y `backups`, ni el dominio ni el servicio importan adaptadores o
  servicios, propios o ajenos.

**`cruces_tablas_test.go`, el SQL:** `TestCrucesDeTablasEntreModulos` lee los textos SQL del código y falla
con un cruce que no está en la lista, y también si queda en la lista uno que ya no existe.

Esa prueba no ve todo. Se le escapan el nombre de tabla puesto con una variable, el SQL armado por partes y
lo que hacen los triggers de las migraciones. Un trigger puede escribir la tabla de otro módulo: por
ejemplo, un cambio en `producto` actualiza `oferta_item`. Los triggers de cada tabla están en
[`generado/tablas.md`](../generado/tablas.md).

## Trampas

- Un método `Con…` que nadie llama en `run` deja la función apagada sin error. En `pos`, `pagos`,
  `contabilidad` y `fiscal` sale la advertencia «dependencias sin conectar»; en los demás, nada.
- Una función que recibe la transacción tiene que usar esa y no abrir otra: hay una sola conexión de
  escritura, y la segunda esperaría a la primera para siempre.
- Una tabla nueva sin dueño en `cruces_tablas_test.go` hace fallar la prueba y el generador de listas.
