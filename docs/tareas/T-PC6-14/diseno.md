# Diseño — T-PC6-14 Backup sin frase en el Cierre Z

Bocetos en `../pos-rediseno/bocetos/T-PC6-14/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC6-14/render/<Nombre>.png`. Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-14 PANTALLAS="…"`. **Para aprobar: solo el Dueño (pantalla de cierre).**

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `FraseSinCargar` | `cargada: false`: aviso rojo fijo + tarjeta «✕ Sin cargar» + «Cargar frase» | `BackupConectada` (T-PC4-03) | 3.3, 3.8, 3.9 |
| `FraseCargada` | `cargada: true`: «Cargada el 15/12/2026» + «Cambiar» | ídem | 3.3, 3.8 |
| `FraseCargarVacia` | Modal «Cargar frase» recién abierto | `UsuariosAlta` (T-PC4-02) | 2.3, 3.5, 3.2 casilla, 3.9 nota fija |
| `FraseCargarDistintas` | 400 `frases_distintas`, con «Ver la frase» marcada | `UsuariosAltaError` | 3.5 campo inválido |
| `FraseCargarInvalida` | 400 `frase_invalida` (texto del contrato, dos renglones) | ídem | 3.5 |
| `FrasePin` | PIN al cargar: «Cargar la frase del backup» | `BackupPin` | 3.7 |
| `FraseCambiar` | Modal «Cambiar frase» con el aviso ámbar de la frase anterior | `UsuariosAlta` | 3.9 |
| `FrasePinCambiar` | PIN al cambiar: «Cambiar la frase del backup» | `BackupPin` | 3.7 |
| `CierreZSinFrase` | Previa del Z sin el campo de la frase (copia exacta de `CierreZ` del lienzo) | `CierreZ` | 2.3 |
| `CierreZCerradoCopia` | `LOCAL`: «Backup · Copia local creada» | `CierreZCerrado` (T-PC4-04) | 3.10 |
| `CierreZCerradoDrive` | `PENDIENTE`: «Backup · Subida a Drive pendiente» | ídem | 3.10 |
| `CierreZCerradoSinFraseDueno` | `SIN_FRASE`, Dueño: aviso grave + «Cargar frase» | ídem + `CierreZAvisos` | 3.9 |
| `CierreZCerradoSinFraseCajero` | `SIN_FRASE`, Cajero: solo el aviso | ídem | 3.9 |
| `CierreZCerradoNoCreado` | `NO_CREADO`: aviso grave | ídem | 3.9 |

## Decisiones
1. **Frase = segunda tarjeta de «Backup»**, debajo de Google Drive, con la misma forma. Sin cargar: aviso rojo fijo arriba (sin ✕ ni botón) y la acción en la tarjeta. Sin descripción bajo el `h2`.
2. **Cargar y cambiar son el mismo modal** (640 de ancho): dos campos, casilla «Ver la frase» (muestra los dos a la vez; es el «botón para verla», con el patrón de casilla que ya existe), nota fija y una primaria «… · PIN». Después, el modal `PIN` con la acción en una línea. Al terminar se cierra y la tarjeta queda «✓ Cargada».
3. **Errores debajo del campo**, textos del contrato: «Escribí la frase.» y la inválida bajo «Frase»; «Las dos frases no coinciden.» bajo «Repetila» (se revisa antes de abrir el PIN). PIN malo o bloqueado: `PinDuenoMalo` y `PinDuenoBloqueado` (T-PC4-02), sin dibujar de nuevo. Si no carga el estado: `BackupNoCarga` (T-PC4-03).
4. **Textos acortados (§4):** «Anotala fuera de la PC. Sin ella no se puede restaurar.» (original: «Anotala fuera de la PC: sin esta frase no se puede restaurar»). «Los backups de antes se abren con la frase anterior.» queda igual, con punto.
5. **Z cerrado, backup bien:** tercer renglón del panel, «Backup · » + `texto` de la respuesta tal cual. `SUBIDO` y `SIN_DATO` usan el mismo renglón; `NO_SUBIDO`, el aviso en ámbar.
6. **Z cerrado, backup grave:** aviso rojo de una línea arriba del panel, sin ✕; el «✓ Turno cerrado» no cambia. Textos propuestos: «No se hizo el backup. Falta cargar la frase.» (`texto`: «No se hizo: faltó la frase del Dueño») y «No se pudo crear el backup.» (`texto`: «No se pudo crear»).
7. `frase_ignorada` no se dibuja: la pantalla deja de mandar la frase. Combinaciones: casilla dentro de un modal de formulario; aviso de una línea sin botón en gestión.

## Preguntas para el Dueño
1. **Botón «Cargar frase» en el aviso del Z (solo Dueño):** en T-PC4-04 decidiste que los avisos no llevan a ningún lado. Acá lo dibujé porque el turno ya cerró y es un toque. Sugerencia: dejarlo; si no, Dueño y Cajero ven lo mismo.
2. **Textos del aviso grave del Z:** ¿los propuestos (decisión 6) o el `texto` de la respuesta tal cual? Sugerencia: los propuestos; es cambio de texto del backend o armado en pantalla.
3. **«Frase inválida» es larga** (contrato). Sugerencia: «Sin espacios al principio o al final y hasta 200 caracteres.».
4. **Al cambiar, ¿las dos notas** (frase anterior + anotala) o solo la de la frase anterior? Sugerencia: las dos.
5. **Enter en el Z:** hoy solo cierra con el foco en la frase (era la barrera). Sin el campo, sugerencia: Enter no cierra; se cierra con el botón o con el foco en él.
