# Usar la caja desde el celular (Tailscale)

Tailscale es un servicio que une la PC del local y los celulares en una red privada. La PC no queda abierta a internet. Si no hacés esto, la caja anda igual.

## Antes de empezar

- La PC con el sistema de caja instalado, y celulares Android con Chrome.
- Una cuenta de Tailscale del local, **en el plan pago**: US$ 8 por usuario por mes (a diciembre de 2026). El plan gratis es solo para uso no comercial. Mirá el precio en tailscale.com/pricing antes de pagar.

## Preparar la PC (una sola vez)

1. Instalá Tailscale como dice tailscale.com/download (Linux) y conectalo con la cuenta del local: `sudo tailscale up`
2. En la página de Tailscale, en **Machines**, ponele a la PC un nombre que no diga nada del local ni de vos (por ejemplo, `mostrador-1`). **Ese nombre queda público para siempre** en los registros de certificados de internet.
3. En **DNS**, activá **MagicDNS** y **HTTPS Certificates**.
4. En **Machines**, menú de la PC, elegí **Disable Key Expiry**. Si no, a los 180 días se corta.
5. No prendas **Funnel**: publica la PC en internet.
6. En la PC, con la caja sin una venta a medio cargar, corré esto y contestá `s`:

```bash
sudo /opt/pos/scripts/mint/configurar-celulares.sh
```

Si algo falla, el mensaje dice qué corregir. Podés correrlo las veces que haga falta.

## Sumar un celular

1. En el celular, instalá la app **Tailscale** y entrá con la cuenta del local. Tiene que quedar conectada.
2. En la PC: **Configuración › Dispositivos › Vincular un celular**.
3. Apuntá la cámara al QR, ponele un nombre y tocá **Vincular**.
4. En el celular, tocá **Instalar la app**.

Cada 180 días Tailscale puede pedir que vuelvas a entrar en el celular: es normal. Para que no pase, elegí **Disable Key Expiry** también en ese celular.

Para que un empleado use su propia cuenta de Tailscale, pedíselo a quien mantiene el sistema: hay que ajustar permisos y no está probado.

## Cómo saber que quedó bien

- En **Configuración › Dispositivos** dice «Los celulares pueden entrar.»
- En **Configuración › Diagnóstico**, el renglón de celulares dice «Listo».
- El celular abre la app y deja entrar con el PIN.

## Celular perdido o robado

1. En la PC: **Configuración › Dispositivos › Dar de baja**. Se corta en el momento.
2. En la página de Tailscale, **Machines**: quitá ese celular.

## Sin luz o sin internet

- **PC apagada:** la app abre y avisa que no hay conexión con el local. Cuando la PC vuelve a prender, todo queda como estaba.
- **Sin internet:** la caja vende igual. Un celular que ya estaba prendido y en el WiFi del local debería seguir entrando (falta probarlo).
- **Celular reiniciado sin internet:** lo más probable es que no pueda entrar hasta que vuelva.
- **Muchos días sin internet:** el certificado puede vencer y los celulares dejan de entrar hasta que vuelva (falta confirmarlo).

## Quitarlo

```bash
sudo /opt/pos/scripts/mint/configurar-celulares.sh --quitar
```

Los celulares siguen en la lista y vuelven a andar si lo configurás de nuevo. Para cortar uno para siempre, dalo de baja.

## Restaurar una copia o cambiar de PC

Al restaurar una copia, los celulares quedan desvinculados: vinculalos de nuevo. En una PC nueva, repetí «Preparar la PC».
