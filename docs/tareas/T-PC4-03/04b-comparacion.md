# Comparación contra los dibujos — T-PC4-03 (sección Backup)

Referencia: `../pos-rediseno/almacen/render/Backup*.png` (y su `.dc.html`). App: `capturas-backup/` de la iteración `20261217-001615-iter-1`, 1366×768. Método: lado a lado, medición de cajas por color en los dos PNG y recortes ampliados ×3. No se miró la barra lateral ni el menú de secciones (otras tareas).

**Veredicto: CAMBIOS REQUERIDOS** (4 correcciones chicas; la estructura coincide al píxel).

Lo que coincide en los 11 estados (medido): cabecera `h2` (490,101) y primaria 240×48 en (1102,84) `#123F33`; tarjetas 852 de ancho en x=489, altos 76 / 70 / 114 / 146 / 480 iguales; separaciones 12 y 10; rótulo «ÚLTIMOS BACKUPS»; insignias (colores y posición derecha 1323); botones de fila de 44; aviso de 852×50 con círculo de 26; modal Esperando 640×460 en (363,154), recuadro del código 592×224, cabecera 72 y pie 88; modal PIN 440×640, «Aceptar» 392×60. Textos idénticos a los dibujos.

| Estado | Coincide | Diferencias | Gravedad |
| :--- | :--- | :--- | :--- |
| `BackupDesconectada` | no | 1) ID de cliente cortado sin «…» (dibujo: `…apps.google...`; app: `…googleus` cortado). 2) El texto de los dos campos arranca en x=526; dibujo x=524 (el dibujo usa relleno 14, la app 16). 3) Puntos del secreto: dibujo chicos con espaciado 3 px (ancho 195 para 16); app son los del navegador, más grandes y juntos. | 1 y 2: corregir · 3: aceptable |
| `BackupDesconectadaConDatos` | sí | «Cambiar datos» 131×44 contra 128×44 e insignia 118 contra 119: solo el ancho del texto (ver nota de letra). | aceptable |
| `BackupPin` | no | Ícono de borrar del teclado: dibujo con contorno (trazo, ✕ adentro); app relleno negro con ✕ blanca. Es del `ModalPIN` compartido. Fondo: dibujo liso `#868C82`; app deja ver la pantalla bajo el velo (`#929394` en la zona clara): convención del dibujo, no diferencia. | para el Dueño (compartido, otra tarea) |
| `BackupEsperando` | no | «Cancelar» mide 110×56; dibujo 108×56 (relleno 0 18 en el dibujo, 0 20 en `.boton-secundario`). Por eso el botón deshabilitado «Esperando que autorices…» arranca en x=692 en vez de 690 (287 de ancho contra 289). Resto igual (código 40/800, «Vence 22:10», ✕ de 48). | corregir |
| `BackupConectada` | sí | Insignias con ✓: 105 y 80 de ancho contra 111 y 84 (el símbolo ✓ sale más angosto y pegado al texto; `Insignia` compartida). Fecha «14/12 21:40» 109 de ancho contra 106. «Desconectar · PIN» 153 contra 151. | aceptable (ver nota de letra) |
| `BackupSinBackups` | sí | Recuadro 852×480, ícono 24×19 en (903,483) y texto en la misma posición. | — |
| `BackupErrorConectar` | sí | Aviso, círculo, negrita + resto y ✕ de cierre en el mismo lugar (texto 236 contra 234). | — |
| `BackupDatosRechazados` | no | 1) Campos inválidos: 401×54 (x=508, y=186); dibujo 399×52 (x=509, y=187): el dibujo lleva borde de 2 px **adentro** de los 52 y la app suma 1 px por fuera (`box-shadow`). 2) ID sin «…» (igual que arriba). 3) Mensaje «✕ Google no aceptó esos datos. Revisalos.» 290 de ancho contra 282 (letra). | 1 y 2: corregir · 3: aceptable |
| `BackupReautorizar` | sí | Insignia 204×24 contra 206×25. | aceptable |
| `BackupNoCarga` | no | «Reintentar» del aviso queda a 8 px del borde derecho (x=1233–1332); dibujo a 4 px (x=1237–1336). El aviso de `BackupErrorConectar` sí usa 4. | corregir |
| `BackupPinDesconectar` | sí | Igual que `BackupPin` (ícono de borrar). La captura tiene 2 puntos cargados y el dibujo 0: es el momento de la captura. Detrás, «Desconectar · PIN» y «Reintentar» se ven deshabilitados mientras está el PIN (el dibujo no muestra fondo). | aceptable |

## Notas

- **Letra:** en textos de 14/600–700 y en la fecha 18/700 la app sale entre 1 % y 3 % más ancha que el dibujo, y los símbolos ✓ y ✕ más chicos. El render del dibujo usa «Adwaita Sans» del sistema y la app Inter embebida (ADR 0076); los tamaños y pesos pedidos coinciden. No es de esta tarea: queda anotado para el Dueño por si quiere revisarlo en general.
- **Conocidas:** ID sin «…» confirmada (va a corregir). «PIN incorrecto» sin «✕» no tiene captura: no se pudo confirmar acá. Aviso de código vencido y fila `SIN_FRASE` no tienen dibujo: para el Dueño.

## Correcciones concretas

1. `frontend/src/components/configuracion/BackupDrive.svelte`, `input#backup-client-id`: agregar `text-ellipsis` (el campo sin foco tiene que terminar en «…»).
2. Mismo archivo, los dos `input.campo-gestion`: relleno horizontal 14 px (`px-[0.8235em]`) para que el texto arranque en x=524; y con `aria-invalid` la sombra hacia adentro (`inset 0 0 0 1px var(--color-error)`) para que el campo mida 399×52. Si se cambia en `app.css` (`.campo-gestion[aria-invalid='true']`) afecta a las demás pantallas: mejor acá.
3. `frontend/src/components/configuracion/BackupEsperando.svelte`, botón «Cancelar»: relleno 0 18 (`px-[1.125em]`) → 108×56.
4. `BackupDrive.svelte`, aviso «No se pudo cargar el backup.»: relleno derecho de 4 px (hoy `AvisoGestion` deja 8): usar el mismo marco del aviso `backup-aviso` (`pr-[0.25em]`) o darle a `AvisoGestion` una variante.

**Ronda 1 aplicada** (e8703d4c): las 5 correcciones de «Corregir» quedaron en `BackupDrive.svelte` y `BackupEsperando.svelte`; lo de «Para el Dueño» está en `04-revision.md` (b6).
