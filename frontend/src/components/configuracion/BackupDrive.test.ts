// Propuesta 0160, punto 4: sin la contraseña de las copias hay un solo cartel arriba, con «Cargar contraseña» en azul.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import BackupDrive from './BackupDrive.svelte'
import type { ClienteBackups } from '../../lib/backupsApi'

const html = (cargada: boolean): string =>
  render(BackupDrive, {
    props: { backups: {} as ClienteBackups, pedirPin: vi.fn(), frase: { estado: { cargada, cargadaEn: null }, noCarga: false, abrir: vi.fn(), reintentar: vi.fn() } },
  }).body

describe('Copias sin contraseña', () => {
  it('un cartel arriba con el botón principal', () => {
    const h = html(false)
    expect(h).toContain('Falta la contraseña de las copias.')
    expect(h).toContain('Sin ella no se arma ninguna.')
    const boton = /<button\b[^>]*data-testid="cargar-contrasena"[^>]*>/.exec(h)?.[0] ?? ''
    expect(boton).toContain('bg-azul')
  })
  it('cargada, no hay cartel', () => {
    expect(html(true)).not.toContain('Falta la contraseña de las copias.')
  })
})
