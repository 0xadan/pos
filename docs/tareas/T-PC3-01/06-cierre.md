# Cierre — T-PC3-01 CUITs, certificados y WSAA

## Qué se hizo
- Datos fiscales completos por CUIT (domicilio, inicio de actividades, IIBB, punto de venta, categoría) con la migración 0018 (solo triggers de coherencia; 0013 intacta por sha256).
- Certificado y clave privada cargados como PEM, validados (par que coincide, CUIT del certificado, clave sin frase), cifrados con AES-256-GCM y AAD por CUIT. Alerta de vencimiento a 30 días o menos.
- TA de WSAA por CUIT para `wsfe`, cifrado en `ta_cifrado`, reutilizado hasta vencer (margen de 10 min), atado a entorno y huella del certificado, con candado por CUIT.
- Firma CMS propia con la biblioteca estándar (sin dependencias nuevas), cliente WSAA con `net/http` y puerto `WSAA` con adaptador falso.
- `POS_ARCA`: `homologacion` (por defecto), `produccion` o `falso`; cualquier otro valor corta el arranque. Dev y e2e usan `falso`.
- Auditoría con PIN para datos fiscales y carga de certificado (`AccionConfiguracionCambiada`, ADR 0037). «Probar conexión» no pide PIN ni audita.
- Pantalla Configuración → CUITs: botón «Datos fiscales», alerta de certificado y «Probar conexión con ARCA», solo con mouse.
- Verificación: `make test` verde (Go 76 paquetes, Vitest 1708), `make lint` verde, `make test-e2e` 179/179, guardarraíles sin errores, RF-09 con trazabilidad 1/1.

## Qué quedó fuera
- Tope con vigencia de RF-09 (T-PC3-09). Por eso RF-09 queda parcial.
- Cliente WSFEv1, `InvalidarTA` ante hora desfasada, cola por CUIT y punto de venta (T-PC3-02 y T-PC3-03).
- Política de facturación y tecla `C` (T-PC3-04); `CUIT_RUBRO` y validaciones de cobro (T-PC3-05).
- Lo facturado, alertas 80/95 %, recategorización (RF-11, RF-70); aviso en Cierre Z y Salud (RF-75, PC-4).
- Generación de clave y CSR desde el sistema, y PKCS#12 (`docs/ideas.md`).
- Homologación real con certificados reales (T-PC3-10).
- Menores diferidos a T-PC3-02 (ver `ESTADO.md`): TA de respaldo sin comparar huella, error de lectura de `LeerTA`, y 409 propio para certificado vencido.
- Riesgo a confirmar en T-PC3-10: la firma CMS del TRA no incluye `signingTime`. Si WSAA la rechaza, se reabre ADR 0037.
- Sugerencia de casos de prueba para el documento maestro (sin editarlo): CP nuevos para el TA reutilizable y la alerta de 30 días.

## Entrada de CHANGELOG
```markdown
- T-PC3-01: **CUITs y certificados de ARCA** (RF-09 parcial: sin tope con vigencia, que llega después). En **Configuración → CUITs** tocás **Datos fiscales** en cada CUIT y cargás domicilio, inicio de actividades, Ingresos Brutos, punto de venta y categoría.
  - **Certificado:** subís el archivo del certificado (`.crt`) y el de la clave (`.key`) con tu PIN. La lista te avisa cuando el certificado vence en 30 días o menos.
  - **Probar conexión con ARCA:** muestra hasta cuándo sirve el certificado y en qué entorno estás, sin cambiar nada y sin pedir PIN.
  - Todo queda guardado cifrado. El certificado y la clave nunca se muestran en pantalla, y cada cambio con PIN queda en la auditoría.
```

## Mensaje de commit propuesto
```text
T-PC3-01: CUITs, certificados y WSAA
```

## Pasos [Persona]
- (ninguno en esta tarea; la homologación real con certificados de ARCA es T-PC3-10)

## Aprobación
- Dueño aprobó: pendiente (Dueño delegado, F7) · Commit: pendiente
