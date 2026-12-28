# Receta: conectar un sistema externo

Para hablar con algo que no es el POS: un servicio de internet o un aparato. Se hace siempre igual: un **puerto** (la
interfaz que declara qué se necesita) y dos **adaptadores**, el real y uno falso para desarrollo y pruebas. No sirve
para sumar un pedido a un servicio que ya está conectado: ahí se amplía su puerto y sus dos adaptadores.

## Antes de empezar

- [Arquitectura: sistemas externos](../arquitectura.md#sistemas-externos) y la skill
  `.agents/skills/hexagonal-puertos/SKILL.md`.
- `.claude/rules/consultas-externas.md`: qué sale hoy a internet, cuándo y con qué datos.
- **Hace falta una decisión del Dueño**, escrita en `docs/decisiones/`. Tiene que decir a qué dirección se le habla,
  qué se le manda, en qué momento, cuánto se espera y qué pasa si no contesta. Una librería nueva también se aprueba:
  hoy todos los servicios se usan con la biblioteca estándar de Go.
- La documentación oficial vigente del servicio. Lo que dice la memoria puede estar viejo.

## Pasos

1. **El puerto**, en `servicio/` del módulo dueño, o en `dominio/` si lo usan varios. Con palabras del negocio, no del
   servicio: «buscar un código», no «GET producto».
2. **El adaptador falso**, en `adaptadores/falso/`. Va primero: con él se programa todo lo demás. Tiene que poder
   fallar y no contestar, no solo salir bien.
3. **El adaptador real**, en `adaptadores/<nombre>/`. Con plazo, con tope de tamaño para la respuesta y con las
   direcciones fijas en el código.
4. **La variable `POS_…`**, en `backend/internal/shared/config/config.go`: el real de fábrica, `falso`, y cualquier
   otro valor corta el arranque.
5. **Elegir cuál se usa**, en una función `…De` de `backend/cmd/server/`, y pasárselo al servicio en `run`.
6. **Que en desarrollo y en las pruebas sea el falso**, en estos cinco lugares:
   - `Makefile`, en `dev-backend`;
   - `frontend/e2e/servidor.sh`;
   - `.github/workflows/ci.yml`;
   - `entorno`, en `backend/cmd/server/main_test.go`;
   - `entornoDesdeCero`, en `backend/cmd/server/fallas_proceso_test.go`.
7. **Que las pruebas no puedan salir a internet**: un `red_test.go` en el paquete del adaptador real, que use
   `redpruebas`. Se copia de otro adaptador.
8. **Una llave** para prenderlo o apagarlo, si el Dueño lo tiene que poder elegir
   ([Opción de configuración](opcion-de-configuracion.md)).
9. **Las credenciales**, si tiene: cifradas, con un propósito propio, y la API contesta solo si están cargadas
   ([shared: seguridad](../modulos/shared-seguridad.md)).
10. **La regla**, en `.claude/rules/consultas-externas.md`: también la carpeta nueva en su encabezado `paths`, para
    que se cargue sola al abrirla.

## Ejemplo para imitar

| Caso | Dónde mirar |
| :--- | :--- |
| Completo, con credenciales y varias pantallas | Google Drive: `backend/internal/backups/adaptadores/google/` y `backend/internal/backups/adaptadores/falso/`, `driveDe` (`backend/cmd/server/drive.go`), `POS_DRIVE`. Commit `453ca2e5`, `docs/decisiones/0051-backup-google-drive.md` |
| Una fuente más de algo que ya existe | Las fotos de supermercados: `backend/internal/catalogo/adaptadores/supermercados/`, `fuentesFotoDe` (`main.go`), la llave `fuentes_codigos`. `docs/decisiones/0135-fotos-de-internet.md` |
| Un aparato | La impresora: `backend/internal/hardware/adaptadores/usblp/` y `backend/internal/hardware/adaptadores/falso/`, `POS_IMPRESORA` |

El de supermercados es el más corto para leer entero. No suma una variable: comparte `POS_EAN` y no se consulta si
vale `falso` o `apagado`.

## Lo que piden las pruebas

De leerlas, no de correrlas con un sistema nuevo:

- `backend/internal/shared/config/config_test.go` compara la configuración entera: el campo nuevo va en lo esperado.
  Cada variable tiene además su prueba (`TestConfig_POS_DRIVE` es el modelo).
- **Nadie pide el adaptador falso ni los cinco lugares del paso 6.** Para el EAN, `TestSinEANReal`
  (`backend/cmd/server/sin_ean_real_test.go`) controla tres: `entorno`, el `Makefile` y `servidor.sh`. El CI no lo
  mira nadie. Lo de `entornoDesdeCero` lo controla `afirmarAdaptadoresFalsos`, en el mismo archivo, solo para los
  sistemas que nombra: sumá el tuyo. Hay otras para ARCA y la impresora. Copiá la del EAN: además revisa que ninguna
  prueba nombre la dirección real.
- `TestMain`, en `sin_arca_real_test.go`, corta toda salida a internet de las pruebas de `cmd/server`. Un cliente HTTP
  con su propio `Transport` se lo saltea.
- `generar.py --check` pide regenerar `configuracion.md` por la variable.

## Qué se olvida siempre

- **Sin internet la caja sigue.** Efectivo, fiado, lo cobrado a mano, la búsqueda y el cierre no pueden depender de
  esto.
- **Nunca adentro de una transacción.** Hay una sola conexión que escribe: esperar a la red ahí frena toda la caja.
- **«No sé» no es «no».** Si no contesta, o contesta algo que no se entiende, no se da por rechazado. Lo que mueve
  plata se consulta antes de repetirlo (`.claude/rules/cobros.md`).
- **Un límite de pedidos** (respuesta 429): esperar lo que diga, con un tope, y no insistir desde dos lugares a la
  vez.
- **Lo que se manda de más.** El código de barras, no el producto; nada del local ni del cliente. `User-Agent`
  genérico.
- **Lo que queda en el registro.** Ni el token, ni la respuesta entera, ni un nombre.
- **La PC instalada.** Si la variable hace falta con otro valor que el de fábrica, va en `scripts/mint/pos.service` y
  en el instalador, y en una PC ya instalada hay que reinstalar
  ([shared: lo base](../modulos/shared-base.md#dónde-tocar)).
- **Si va en una imagen o un pedido del navegador**, la política de seguridad de la página lo bloquea. Siempre lo pide
  el servidor.

## Cómo comprobarlo

El adaptador real se prueba contra un servidor de mentira (`httptest`), con respuestas copiadas de la documentación:
bien, vacía, cortada, demasiado grande, tarde y con un código de error. Desde `backend/`:

```bash
go test ./internal/shared/config ./internal/<módulo>/adaptadores/...
go test ./cmd/server -run 'TestSin|TestSoloLoopback|TestArranque'
```

La prueba contra el servicio verdadero es a mano y la hace el Dueño, con sus credenciales, fuera de `make test`.
