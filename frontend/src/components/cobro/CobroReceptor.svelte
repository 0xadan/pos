<script lang="ts">
  // Datos del cliente para la factura (RN-09, ADR 0041; lienzo K-Receptor): paso propio del cobro. Solo presentación:
  // los valores y la validación viven en ModalCobro (lib/cobro, lib/fiscalCobro).
  import { TIPOS_DOCUMENTO } from '../../lib/cobro'
  import Aviso from '../base/Aviso.svelte'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'

  interface Props {
    obligatorio: boolean
    enviando: boolean
    docTipo: 80 | 86 | 96
    docNro: string
    condicionIva: string
    condiciones: Array<{ id: number; descripcion: string }>
    /** Mensaje del documento mal escrito; null si es válido o está vacío. */
    errorDoc: string | null
    onTipo: (tipo: 80 | 86 | 96) => void
    onNro: (nro: string) => void
    onCondicion: (id: string) => void
  }
  const { obligatorio, enviando, docTipo, docNro, condicionIva, condiciones, errorDoc, onTipo, onNro, onCondicion }: Props = $props()

  const OPCIONES_DOC = TIPOS_DOCUMENTO.map((d) => ({ id: String(d.tipo), nombre: d.nombre }))
</script>

<div class="flex flex-col gap-3" data-testid="bloque-receptor">
  <h3 class="m-0 text-pantalla font-extrabold">Datos del cliente para la factura</h3>
  {#if obligatorio}
    <Aviso tipo="atencion">
      <b>Esta venta pasa el tope para facturar sin datos.</b>
      <span class="text-tinta-suave">Hace falta el documento del cliente.</span>
    </Aviso>
  {/if}
  <div>
    <div class="mb-1 text-minimo font-semibold text-tinta-suave">Documento</div>
    <FilaBotones
      etiqueta="Tipo de documento"
      testid="receptor-doc-tipo"
      opciones={OPCIONES_DOC}
      elegido={String(docTipo)}
      onElegir={(t) => onTipo(Number(t) as 80 | 86 | 96)}
      deshabilitado={enviando}
      estirar
      sinFoco
      class="[&>button]:h-8"
    />
  </div>
  <div class="flex items-start gap-3">
    <Campo
      rotulo="Número"
      class="min-w-0 flex-1"
      data-texto-libre="true"
      inputmode="numeric"
      aria-label="Número de documento"
      disabled={enviando}
      error={errorDoc}
      value={docNro}
      oninput={(ev) => onNro((ev.currentTarget as HTMLInputElement).value)}
    />
    <ListaElegir
      rotulo="Condición frente al IVA"
      class="min-w-0 flex-1"
      value={condicionIva}
      opciones={condiciones.map((c) => ({ id: String(c.id), nombre: c.descripcion }))}
      disabled={enviando}
      data-testid="receptor-condicion"
      onchange={onCondicion}
    />
  </div>
  <p class="m-0 text-detalle text-tinta-suave">Con «Identificar cliente» es opcional y se puede saltear. Una vez cargado no se cambia en este cobro.</p>
</div>
