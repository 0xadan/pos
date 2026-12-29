<script lang="ts">
  import { onMount, tick, untrack } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import Barra from '../componentes/Barra.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { codigoVisible, limpiarCodigo, puedeVincular } from '../lib/enlace'

  let { codigoInicial, vincular }: { codigoInicial: string | null; vincular: (codigo: string, nombre: string) => Promise<void> } = $props()

  let codigo = $state(untrack(() => codigoVisible(codigoInicial ?? '')))
  let nombre = $state('')
  let mandando = $state(false)
  let errorCodigo = $state<string | null>(null)
  let errorNombre = $state<string | null>(null)
  let errorGeneral = $state<string | null>(null)
  let campoCodigo = $state<HTMLInputElement>()

  // El código del enlace (también si se escanea otro con la pantalla abierta).
  $effect.pre(() => {
    if (codigoInicial !== null) codigo = codigoVisible(codigoInicial)
  })

  // Sin QR se empieza por el código; con QR (al abrir o con la pantalla ya abierta) falta el nombre.
  let campoNombre = $state<HTMLInputElement>()
  onMount(() => {
    if (codigo === '') campoCodigo?.focus()
  })
  $effect(() => {
    if (codigoInicial !== null) campoNombre?.focus()
  })

  async function enviar(e: SubmitEvent) {
    e.preventDefault()
    if (mandando || !puedeVincular(codigo, nombre)) return
    mandando = true
    errorCodigo = errorNombre = errorGeneral = null
    try {
      await vincular(limpiarCodigo(codigo), nombre.trim())
    } catch (x) {
      if (!(x instanceof ErrorApi)) errorGeneral = 'Algo falló. Probá de nuevo.'
      else if (x.codigo === 'codigo_invalido') errorCodigo = x.message
      else if (x.codigo === 'nombre_repetido' || x.codigo === 'nombre_invalido') errorNombre = x.message
      else errorGeneral = x.codigo === 'sin_conexion' ? 'No se pudo conectar con el local. Probá de nuevo.' : x.message
    }
    mandando = false
    if (errorCodigo !== null) {
      await tick()
      campoCodigo?.focus()
      campoCodigo?.select()
    }
  }
</script>

<Barra titulo="Vincular este celular" />
<form class="pantalla" onsubmit={enviar}>
  <main class="cuerpo amplio">
    <p class="nota">Pedí un código en la PC de la caja:</p>
    <ol class="pasos">
      <li>Abrí Configuración › Dispositivos.</li>
      <li>Tocá «Vincular un celular».</li>
      <li>Apuntá la cámara al QR, o escribí el código acá.</li>
    </ol>
    <label class="campo" class:mal={errorCodigo !== null}>
      <span>Código de 6 números</span>
      <span class="caja">
        <input
          bind:this={campoCodigo}
          type="text"
          inputmode="numeric"
          name="codigo-vinculo"
          autocomplete="off"
          value={codigo}
          oninput={(e) => (codigo = e.currentTarget.value = codigoVisible(e.currentTarget.value))}
          aria-invalid={errorCodigo !== null}
          aria-describedby={errorCodigo !== null ? 'e-codigo' : undefined}
        />
      </span>
      {#if errorCodigo !== null}<span class="ayuda" id="e-codigo" role="alert"><Icono nombre="error" />{errorCodigo}</span>{/if}
    </label>
    <label class="campo" class:mal={errorNombre !== null}>
      <span>Nombre de este celular</span>
      <span class="caja">
        <input
          bind:this={campoNombre}
          type="text"
          name="nombre-celular"
          autocomplete="off"
          maxlength="40"
          bind:value={nombre}
          aria-invalid={errorNombre !== null}
          aria-describedby={errorNombre !== null ? 'e-nombre' : undefined}
        />
      </span>
      {#if errorNombre !== null}<span class="ayuda" id="e-nombre" role="alert"><Icono nombre="error" />{errorNombre}</span>{/if}
    </label>
    {#if errorGeneral !== null}<p class="fallo" role="alert"><Icono nombre="error" />{errorGeneral}</p>{/if}
  </main>
  <div class="pie-fijo-app">
    <button type="submit" class="btn lleno principal crece" disabled={mandando || !puedeVincular(codigo, nombre)}>Vincular</button>
  </div>
</form>
