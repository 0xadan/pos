# Para el Dueño — pendientes tuyos

Lo que solo vos podés hacer o decidir. Ninguno frena el trabajo de los agentes. Los agentes **no leen** este archivo en cada iteración: lo que una corrida necesita preguntarte aparece en `make autonomo-estado`, y al cerrarse se copia acá.

## Hasta PC-3 (pasado desde `historial/AUTONOMO-2026-12.md`)
- **Cierre de PC-3 (delegado):** el Dueño delegado decidió corregir C1, C2, H3 y H2 antes del tag y diferir H1, H11 e I1 con condiciones (ver «Decisión del Dueño delegado» en `docs/tareas/AUDITORIA-PC-3.md`). Falta tu OK. También: sumar al plan una tarea «menores PC-3» (H1 y menores de la auditoría, ver `docs/ideas.md`) y revisar lo de H14 (corrida real de T-PC3-10, propuestas 0032–0034, ADR 0041).
- **T-PC2-07 (opcional, cuando tengas credenciales reales a mano):** cobrar un mixto real (QR + efectivo) y confirmar una transferencia a mano para ver que después queda "A revisar · vinculado a la venta N". No bloquea nada: la tarea no tiene marca `[Persona]` y quedó cerrada. Pasos en `docs/tareas/T-PC2-07/06-cierre.md`.
- **T-PC2-08 (opcional):** corrida real de 50 cobros QR con tu token de Mercado Pago; guía y consulta SQL en `docs/tareas/T-PC2-08/persona.md`. PC-2 no se marca terminada sin tu OK.
- **Cierre de PC-2:** lo aprobó el Dueño delegado; falta tu OK. Pendiente tuyo para la validación final: ver `docs/tareas/CIERRE-PC-2.md`.
- **T-PC3-06 — [Persona] recomendado antes de producción:** con `POS_IMPRESORA` real, vender con transferencia y cliente identificado, imprimir la factura en la TM-T20II y escanearla con el celular. Tiene que llevar a la página de ARCA. Si el símbolo no entra, la impresora lo omite sin error.
- **T-PC3-06 — propuesta tuya para la factura del cobro de cuenta (`Alt+W`, CP-47):** hoy no sale factura y no tiene tarea. Hace falta decidir si debe salir, con qué concepto y a nombre de quién. Después se arma la propuesta en `docs/propuestas/`.
- **T-PC3-07 — aprobar o no la propuesta 0032** (`docs/propuestas/0032-nota-credito-en-11-1-y-7-2.md`): NC impresa en 11.1, `devolucion_nc` en 7.2 y la aclaración de RN-01 y RF-86 del ajuste de fiado. No bloquea nada; el maestro no se editó.
- **T-PC3-08 — aprobar o no la propuesta 0033** (`docs/propuestas/0033-rn21-contingencia-fiscal.md`): suma a RN-21 Reenviar, Descartar y Destrabar con PIN y auditoría y aclara 7.4. El código ya lo hace; el maestro no se editó.
- **T-PC3-10 — corrida real en homologación [Persona]:** con tu certificado de homologación exclusivo del subcomando y un PV de prueba que la caja no use, corré `pos-server homologacion` en una sola invocación (incluido `--condicion-invalida`). Guion, chequeos y lo que tenés que devolver en `docs/tareas/T-PC3-10/persona.md`. No bloquea nada más: la tarea queda `cerrada salvo [Persona]`.
- **T-PC3-10 — certificados de producción y paso a producción [Persona]:** certificado de producción, PV exclusivo del POS, topes y `POS_ARCA=produccion`, con la primera factura de prueba chica y una semana con 0 incidentes. Todo en `docs/runbooks/produccion-arca.md`.
- **T-PC3-10 — base limpia obligatoria antes de producción:** la base del local no puede tener ni un comprobante de homologación. El tope suma por CUIT sin mirar el PV, así que un CAE de prueba contaría como facturado de verdad y podría reimprimirse. Chequeos (paso 1 del runbook): `comprobante_fiscal` y eventos de facturación sin procesar en el outbox, los dos en 0. No hay alternativa con un PV nuevo.

## T-PC4-03 Backup a Google Drive
- Revisar el ADR 0051 (decisión 13 y la del PIN de ~30 min) y aprobar o no la propuesta 0036 (tablas de backup en 7.2).
- [Persona] `docs/tareas/T-PC4-03/persona.md`: app de Google Cloud. Los nombres de la consola están escritos de memoria: confirmarlos.
- Hueco: un Cierre Z con Drive desconectada no se sube nunca desde la pantalla.

## PC-5 con pantallas (cierre 2026-12-18)
- **Decisión 9 no cumplida:** en la caja, la línea de una oferta de precio no dice «Precio de oferta» porque el ítem del ticket no trae el tipo de oferta. Corrección de backend sugerida: `oferta_tipo` en el ítem. ¿La sumamos?
- Activar un borrador forzado bajo el piso deja dos `OFERTA_BAJO_PISO` en la auditoría (O4). Sin consecuencia de dinero; ¿lo dejamos?
- «✓ Sin fondo» se pierde al salir de la ficha del producto (la API no lo informa; vuelve con el 409).
- [Persona] Probar en la PC del local (Tauri/WebKitGTK): el portapapeles y WhatsApp Web de «Publicar», y la webcam de la ficha.
- «Ir a Configuración» del asistente abre Opciones (no hay sección de la IA).
- El visor sigue usando la sesión de la caja, sin dispositivo VISOR propio (RNF-04) hasta la fase Android.
- Lista (b) de H13: AD-2 y AD-4 ya confirmadas; siguen sin decidir los costos a Gemini (ADR 0058 #5, decidido en `CLAUDE.md`) y confirmar los ADR 0058 y 0059 con la primera consulta real.
- Caja y cobro (los decidís vos): el PIN del fiado sobre el límite no tiene teclado numérico en pantalla (ADR 0028, viene de PC-4); la cabecera del ticket cuenta las líneas de oferta como artículos («6 artículos» con 4 productos y 2 ofertas; «1 artículos»); la tarjeta cruzada («Sumá Queso…») se pierde al recargar la página.
- Ofertas: se pueden activar sin aviso con un precio igual o mayor al normal (la caja cobra el normal, sin sobreprecio); los mensajes de validación (margen mínimo en pb en vez de %, precio 0) son poco claros.

## PC del local (2026-12-20)
- **Confirmado (propuesta 0064 aplicada en maestro v3.19):** **Elipos 4210** (táctil, Intel Core i5-4210U, **4 GB RAM**, **128 GB SSD**, **Linux Mint Xfce**).
- **Datos por confirmar del equipo:** resolución real de la pantalla (`1366×768` vs `1024×768`), si el táctil es capacitivo o resistivo, y la versión exacta de Linux Mint Xfce. Medir `RNF-02` al instalar.
- **Otros periféricos si querés registrarlos:** balanza etiquetadora, lector de códigos, cajón, UPS (T-PC6-17), segunda pantalla/webcam y terminal(es) MP Point.

