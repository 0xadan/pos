# Revisión — T-AND1-01

Diff revisado: `eecead74`..working tree
Revisores: alcance, seguridad, datos, pruebas, caja, disenador · Rondas: 1 y 2

## Hallazgos consolidados
| # | Sev. | Archivo | Hallazgo | Revisor | Resolución |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | `e2e/celular.spec.ts` | Ninguna prueba citaba CP-119 | alcance | corregido |
| 2 | MENOR | `vistas/Seccion.svelte` | Compras no distingue «solo Faltantes» para el Cajero (supuesto P7) | alcance | anotado en `03-implementacion.md` |
| 3 | IMPORTANTE | `usuarios/celular.go`, `bloqueo.go` | Un celular perdido puede bloquear el PIN del Dueño una y otra vez, y así impedir su propia baja | seguridad | corregido: los PIN malos de un celular se cuentan aparte y no bloquean la caja; un bloqueo de la caja sí vale en el celular |
| 4 | IMPORTANTE | `usuarios/bloqueo.go`, `pin.go` | Muchos PIN juntos desde un celular hacen esperar al PIN de la caja (un solo Argon2) | seguridad | corregido: un solo PIN de celular a la vez, con el bloqueo mirado ya con el turno |
| 5 | IMPORTANTE | `usuarios/servicio.go`, `celular.go` | Cambiar el PIN del Dueño, o restablecerlo por terminal, no corta su sesión en los celulares | seguridad | corregido: la llave vale solo con el PIN con el que se abrió |
| 6 | MENOR | `usuarios/cajeros.go` | Cambiar el PIN de un Cajero no lo saca de los celulares | seguridad | corregido |
| 7 | MENOR | `diagnostico/celulares.go` | No ve un Funnel dejado en una terminal (`Foreground`) | seguridad | corregido |
| 8 | MENOR | `configurar-celulares.sh` | El estado de Tailscale, con correos, va como argumento de un proceso | seguridad | corregido: sin los demás equipos y por entrada estándar |
| 9 | MENOR | `cmd/server/celulares.go` | Con la caja detenida, otro programa de la PC podría tomar el puerto 7071 | seguridad | anotado en el ADR 0142 |
| 10 | IMPORTANTE | `Dispositivos.svelte` | Cancelar el PIN perdía el foco; en «Listo» y «El código venció», Escape y Enter dejaban de andar | caja | corregido, con prueba |
| 11 | IMPORTANTE | `Dispositivos.svelte`, `Configuracion.svelte` | Escanear con una ventana abierta sonaba pero no decía «Cerrá esta ventana antes de escanear.» (RN-15) | caja | corregido, con prueba |
| 12 | MENOR | `vistas/NoVinculado.svelte` | Título y cuerpo dicen lo mismo; viene de la lámina | caja | corregido en la app y en la lámina |
| 13 | MENOR | `celular.svelte.ts` | La lista de personas no se volvía a pedir sola al volver la conexión | caja | corregido, con prueba |
| 14 | MENOR | `celular.svelte.ts` | Atrás no cerraba la guía de instalación abierta desde Más | caja | corregido, con prueba |
| 15 | IMPORTANTE | `Vincular.svelte`, `PinDeNuevo.svelte` | Sin foco inicial en el código y en el PIN | disenador | corregido en Vincular; el PIN se comprueba con prueba |
| 16 | IMPORTANTE | `celular.svelte.ts` | Tras «Probar de nuevo», la franja seguía en «Sin conexión» hasta el próximo reintento | disenador | corregido |
| 17 | IMPORTANTE | `Dispositivos.svelte` | El renglón que se da de baja no quedaba marcado | disenador | corregido |
| 18 | IMPORTANTE | láminas de la PC | «⚠ 1» en el menú de Configuración: ninguna sección lo tiene | disenador | se saca de las dos láminas |
| 19 | IMPORTANTE | `android/sistema.css` | El valor de los campos salía gris y en negrita solo en la lámina | disenador | se corrige la lámina |
| 20 | MENOR | `Dispositivos.svelte` | «Vinculado» hoy va con hora, y «Último uso» de un recién vinculado no queda en «—» | disenador | corregido |
| 21 | MENOR | ventanas, tamaño de «Dar de baja», vacío, foco en «Cerrar», carga de arranque | La app usa las piezas comunes del POS; la lámina difiere en píxeles | disenador | queda como en el resto del POS |
| 22 | MENOR | `usuarios/celular.go` | Entrar o salir en un celular retiene un candado que usa la caja mientras espera la conexión de escritura | datos | corregido |
| 23 | MENOR | `sesion/celulares_test.go` | Ninguna prueba hace fallar la base en el alta, la baja o la restauración | datos | corregido |
| 24 | IMPORTANTE | pruebas de Go | Sobrevivían: llave del Dueño tras pasar a un Cajero; el tic que vence; avisos del alta y del quinto error; PWA con el Dueño guardado; entrar en un celular dado de baja | pruebas | corregido |
| 25 | IMPORTANTE | `sw.js.tmpl` | Solo se probaba `fetch`: faltan `install`, `activate` y `message` | pruebas | corregido: `TestServiceWorker_*`, 13 mutaciones mueren |
| 26 | IMPORTANTE | `celular.svelte.ts` | El estado de la app no tenía pruebas propias | pruebas | corregido: `celular.svelte.test.ts`, 24 mutaciones mueren |
| 27 | IMPORTANTE | `instalacion_test.sh` | Sin prueba: 443 ocupado, HTTPS apagado, Funnel después de `serve`, vuelta atrás y sin root | pruebas | corregido |
| 28 | MENOR | `celulares_arranque_test.go`, `avisos_test.go`, `operador.go` | Puerto libre en carrera, cita de CP-105 de más, y `RecordarVerificacion` sin prueba directa | pruebas | corregido |

## Veredictos
- revisor-alcance: cambios requeridos (1), corregido.
- revisor-seguridad: cambios requeridos (3, 4 y 5).
- revisor-caja: cambios requeridos (10 y 11), corregidos.
- disenador: cambios requeridos (15 a 19), corregidos.
- revisor-datos: APROBADO, con dos menores (22 y 23).
- revisor-pruebas: cambios requeridos (24 a 27). 81 mutaciones, 22 sobrevivientes, 2 de ellas redundantes.

## Ronda 2 (última, solo lo corregido)
| # | Sev. | Archivo | Hallazgo | Revisor | Resolución |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 29 | MENOR | `usuarios/pin_celular.go` | Si fallaba la auditoría, el PIN errado de un celular no se contaba | seguridad | corregido: se cuenta antes de escribir; con prueba vista fallar |
| 30 | MENOR | ADR 0143 | «Desbloquear» no aparece si el bloqueo es solo del celular | caja | corregido el texto |
| 31 | MENOR | `celular.svelte.ts` | Vencer o la baja con la guía de instalación abierta dejaba un Atrás que no hacía nada | caja | corregido, con prueba vista fallar |
| 32 | MENOR | `Dispositivos.svelte` | Falla al pedir otro código: el foco podría perderse | caja | no era un defecto: la prueba nueva pasa sin tocar el código. Queda la prueba |
| 33 | MENOR | `Dispositivos.svelte` | El error de la baja tapaba el aviso del lector (RN-15) | caja | corregido, con prueba vista fallar |
| 34 | MENOR | lámina 04c y lienzo | El ícono del error medía 24 px y en la app 16 | disenador | corregida la lámina, también en el lienzo publicado |
| 35 | MENOR | `vistas/Vincular.svelte` | Un QR leído con la pantalla abierta no pasaba el foco al nombre | disenador | corregido, con prueba vista fallar |
| 36 | IMPORTANTE | `usuarios/pin_celular.go`, `operador.go` | Sin prueba: bloqueo de la caja, conexión cortada y PIN cambiado durante el cálculo | pruebas | tres pruebas en `celular_pin_carrera_test.go` |
| 37 | IMPORTANTE | `configurar-celulares.sh` | Sin prueba: Funnel ya prendido antes de `serve`, vuelta atrás con una configuración anterior y caja que no queda andando | pruebas | una ampliada y dos nuevas en `instalacion_test.sh` |
| 38 | MENOR | `pin_celular.go`, `celular.go`, `configurar-celulares.sh` | Sin prueba: el bloqueo más largo, la base ilegible en el tic, el 443 compartido y `serve` que no prende | pruebas | cuatro pruebas |
| 39 | MENOR | `celular_pin_test.go` | Una espera sin vencimiento | pruebas | 20 s de plazo |

## Veredictos de la ronda 2
- Seguridad, caja y disenador: APROBADO.
- revisor-pruebas: cambios requeridos, solo pruebas; ningún defecto en el código. 82 mutaciones, 16 sobrevivientes: 5 equivalentes y 11 sin prueba. El orquestador sumó las pruebas y repitió esas 11 mutaciones: las 11 detectadas. No hay una tercera ronda (tope de dos).
