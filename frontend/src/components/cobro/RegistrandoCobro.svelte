<script lang="ts">
  // «Registrando el cobro…» (lienzo K-Registrando): solo cuando tarda; la barra va y viene.
</script>

<div class="flex flex-col items-center gap-3 pt-8.5 pb-6.5 text-center" role="status" data-testid="cobro-registrando">
  <b class="text-cifra">Registrando el cobro…</b>
  <div role="progressbar" aria-label="Registrando" class="h-1.5 w-80 max-w-full overflow-hidden rounded-full bg-linea">
    <div class="barra h-full w-[38%] rounded-full bg-azul"></div>
  </div>
  <span class="max-w-105 text-control text-tinta-suave">Suele tardar menos de 5 segundos. No apagues la PC: la ventana se cierra sola.</span>
</div>

<style>
  .barra {
    margin-left: 31%;
  }
  @media (prefers-reduced-motion: no-preference) {
    .barra {
      margin-left: 0;
      animation: vaiven 1.4s ease-in-out infinite alternate;
    }
  }
  @keyframes vaiven {
    from {
      transform: translateX(0);
    }
    to {
      transform: translateX(163%);
    }
  }
</style>
