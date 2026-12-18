# Revisión — T-PC6-18 Carteles de ofertas con los modelos del Dueño

Revisores: alcance, datos, dinero, pruebas, seguridad, caja, disenador

Ronda 1 (2026-12-16), sobre `git diff $(git merge-base HEAD main)..7e8fcbc` (más el reintento de una oferta vencida, que ahora devuelve `oferta_no_imprimible` como dice el contrato). Sin BLOQUEANTES. Dos IMPORTANTES (dinero y pruebas), corregidos en la ronda 1 de correcciones.

## revisor-alcance
- Sin BLOQUEANTES ni IMPORTANTES. Todas las pruebas del «Plan de pruebas» existen con su nombre, incluidas `TestCartelesPDF_VersionVieja409` y `TestCartelesPDF_OfertaNoImprimible409`; RF-16 y CP-73 citados (`TestCPNuevo0043_CartelCantidadPorLaCola`); mensajes iguales al contrato; maestro sin tocar; sin frontend ni dependencias nuevas.
- MENOR: `TestContenidoNeto_API` vive en `catalogo/adaptadores/http/contenido_neto_test.go`. → **Aceptado** (es el paquete de la API).
- MENOR: mensajes del PDF por cartel fuera del contrato («Falta la versión del cartel N.», «El cartel N no es un PNG válido.»). → **Aceptado**; anotado en `ESTADO.md` y en `FRONTEND-PENDIENTE.md` (F7).
- MENOR: ADR 0068, `CLAUDE.md` y `docs/ideas.md` quedan para F6. → En F6.

## revisor-datos
- Sin BLOQUEANTES ni IMPORTANTES. Migración 0055 nueva; `cola_cartel` sin DELETE ni REPLACE, UPDATE acotado, finales; tope de 20 contado e insertado en la misma transacción `IMMEDIATE` con el trigger de respaldo; `Enviar` fuera de toda transacción; UPDATE con `WHERE estado='PENDIENTE'` y una fila afectada; contenido neto conservado en PUT y rechazado en pesables antes del trigger.
- MENOR: el comentario del trigger `cola_cartel_sin_reemplazo` dice que sin `recursive_triggers` el REPLACE no dispara el DELETE, y la conexión los tiene activos. → **Sin cambio** (el trigger es correcto; una migración aplicada no se edita): se aclara en el ADR 0068 en F6.
- MENOR: el repositorio reconoce el tope por el texto del trigger. → **Aceptado**: el servicio valida antes; la prueba `TestColaCartel_ColaLlena20` cubre el camino entero.
- MENOR: `ReintentarCartel` tiene el candado de la cola mientras imprime (un descarte espera hasta 10 copias). → **Aceptado** (evita carreras).
- MENOR: si falla `MarcarImpresa` tras imprimir, queda PENDIENTE con `puede_haber_salido`. → **Aceptado** (lo avisa la pantalla).

## revisor-dinero
- Sin BLOQUEANTES. Caso de referencia verificado a mano (300000, 50000, 16 %, 166667 por kg). Ninguna división de importes fuera de `shared/dinero`.
- IMPORTANTE: `CantidadMinima*1000` y `n*contenido` sin acotar en `partes.go`. → **Corregido**: `ArmarPartes` rechaza N fuera de 2..100.000 y contenido > 1.000.000 (los mismos topes de `Validar` y de la migración; producto máximo 1e11), con la constante `maxCantidadMinima` compartida con `Validar`; prueba `TestPartesCartel_TopesSinDesborde`.
- MENOR: `PrecioCadaUna` no rechazaba precio negativo. → **Corregido**: `ErrPrecioInvalido`, caso nuevo en `TestPrecioCadaUna`.
- MENOR: suma del COMBO sin verificación. → **Aceptado** (importes de `ImporteLinea` ya acotados por la validación de la oferta).
- MENOR: nombre `ContenidoMilesimas` guarda g o ml enteros. → **Sin cambio**: el nombre sale del maestro 7.2 (propuesta 0043, `contenido_milesimas`).

## revisor-pruebas (riesgo alto)
- 7 mutaciones, 5 muertas: redondeo de `PrecioCadaUna`, `dos_por_uno` con `<=`, polaridad del PDF, `PuedeHaberSalido` sin `IntentoEn`, `segunda_al_50` con `>=`.
- IMPORTANTE: la ventana de doble clic (`<` contra `<=`) sobrevivía: la prueba saltaba de 9 s a 11 s. → **Corregido**: `TestColaCartel_DobleClicImpresaMenos10s` prueba 10 s justos (reimprime); la mutación `<=` ahora falla.
- MENOR: el tope `>` en vez de `>=` del servicio sobrevive porque lo frena el trigger. → **Aceptado**: la defensa en la base es la que manda; la prueba cubre la 21.ª rechazada de punta a punta.

## revisor-seguridad
- Sin BLOQUEANTES ni IMPORTANTES. Las 8 rutas nuevas vedadas al Cajero, con prueba; `MaxBytesReader` por ruta; `DecodeConfig` y peso antes de decodificar; `DecodedLen` antes del base64; una imagen por vez en el PDF; nunca se devuelve la imagen; logs sin contenido.
- MENOR: sin límite de PDF simultáneos. → **Aceptado** (solo `127.0.0.1`, un Dueño); a `docs/ideas.md` si hiciera falta.
- MENOR: el PDF lee el cuerpo antes de validar `por_hoja`. → **Aceptado** (acotado a 28 MiB y 15 s).
- MENOR: prueba de bomba de descompresión. → Ya cubierta: `TestRaster_*` rechaza por `DecodeConfig` antes de `png.Decode`.
- MENOR: fallo de lectura no de tamaño se informa como PNG inválido. → **Aceptado** (no filtra detalles).

## Pantalla (modo frontend, 2026-12-18)
- revisor-alcance: sin bloqueantes. MENORES aceptados: «ayer HH:MM» en la hora de la fila (viene del dibujo de Impresos) y vacíos «No hay carteles impresos/descartados.»; Vacia y Error comparten prueba (los dos estados verificados en ella).
- revisor-caja: sin bloqueantes. MEDIO: Enter sobre un botón de «Carteles» no hacía nada. → **Corregido**: `confirmar()` activa el botón enfocado; prueba `Enter sobre «Descartar»`. BAJO: foco al pasar a «Carteles» queda en la pestaña elegida (sin cambio).
- disenador (`comparacion.md`): 9 diferencias; 7 corregidas, 2 menores aceptadas, 3 para el Dueño.
