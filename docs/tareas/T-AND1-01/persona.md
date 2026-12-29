# [Persona] — T-AND1-01 Entrar al sistema desde un celular real

**Lo hace el Dueño.** Ningún agente simula este paso.

## Qué necesitás
- La PC del local con una versión que ya tenga «Configuración › Dispositivos». Si no aparece, primero actualizá el sistema.
- Un celular Android con Chrome, y su contraseña de Play Store a mano.
- Una cuenta de Tailscale del local en el plan pago (US$ 8 por usuario por mes a diciembre de 2026; mirá el precio antes de pagar). El gratis es solo para uso no comercial.
- Tu PIN del Dueño y la contraseña de administrador de la PC.
- Un rato sin clientes: la caja se reinicia una vez, y después hay que apagar la PC.

## Pasos

**A. Tailscale en la PC**
1. Creá la cuenta en tailscale.com y contratá el plan.
2. En la PC, instalalo como dice tailscale.com/download (Linux) y conectalo:
   ```bash
   sudo tailscale up
   ```
3. En la página de Tailscale:
   - **Machines:** ponele a la PC un nombre que no diga nada del local ni de vos (por ejemplo, `mostrador-1`). Hacelo **antes** del paso 5: queda público para siempre.
   - **Machines**, menú de la PC: **Disable Key Expiry**.
   - **DNS:** activá **MagicDNS** y **HTTPS Certificates**.
   - No prendas **Funnel**.

**B. Preparar la entrada**

4. Cerrá la venta que haya a medio cargar.
5. Corré esto, leé lo que muestra y contestá `s`:
   ```bash
   sudo /opt/pos/scripts/mint/configurar-celulares.sh
   ```
6. Abrí la caja y hacé una venta de prueba: tiene que andar igual que siempre.

**C. El celular**

7. Instalá la app **Tailscale** y entrá con la cuenta del local. Dejala conectada.
8. En la PC: **Configuración › Dispositivos › Vincular un celular**, con tu PIN.
9. Apuntá la cámara al QR, ponele un nombre y tocá **Vincular**.
10. Tocá **Instalar la app** y abrila desde el ícono.
11. Elegí tu nombre y poné tu PIN.

**D. Probar**

| # | Qué hacer | Qué tiene que pasar |
| :-- | :--- | :--- |
| 1 | Mirar la caja después de vincular | Sigue abierta, sin pedir nada |
| 2 | Cerrar la app del todo y abrirla | Sigue vinculada y te pide el PIN |
| 3 | Entrar como un cajero, cerrar y abrir | Entra directo, sin PIN |
| 4 | Con la app abierta como Dueño, no tocarla por 15 minutos | Pide el PIN de nuevo |
| 5 | Poner mal tu PIN 5 veces en el celular | El celular te hace esperar 5 minutos; en la caja tu PIN anda |
| 6 | Usar la app con datos móviles, sin el WiFi del local | Entra igual |
| 7 | Cortar internet en el local, con el celular en ese WiFi | La caja vende igual. Anotá si el celular entra o no |
| 8 | Apagar la PC y abrir la app | Abre y dice que no hay conexión. Al prender la PC, vuelve sola |
| 9 | En la PC, dar de baja el celular | El celular dice «Celular dado de baja» |
| 10 | Vincularlo de nuevo | Entra con un código nuevo |

## Qué deberías ver
- Si sale bien: Dispositivos dice «Los celulares pueden entrar.» y en Diagnóstico el renglón «Celulares» dice «Listo».
- Si el paso 5 falla: no cambia nada, o vuelve a como estaba, y dice qué corregir. Se puede repetir.
- Si querés sacarlo todo:
  ```bash
  sudo /opt/pos/scripts/mint/configurar-celulares.sh --quitar
  ```

## Qué anotar y devolver
- De las 10 pruebas, cuáles salieron bien y qué mostró la pantalla en las que no.
- El modelo del celular y la versión de Android.
- Si el paso 5 falló, el mensaje que mostró.
- ⚠️ No pegues contraseñas, el PIN, el código de vinculación ni la cuenta de Tailscale en el chat ni en el repositorio.

Más detalle y casos raros: `docs/runbooks/celulares-tailscale.md`.

## Resultado (lo completa el agente con lo que informa el Dueño)
- Fecha: …
- Resultado: …
