import { describe, expect, it } from 'vitest'
import { buildTag, runCli, scratchDir } from '../testUtils'

describe('the root command', () => {
  it('with no command, asks for a range', async () => {
    const result = await runCli(scratchDir())

    expect(result.status).toBe(1)
    expect(result.stdout).toContain('specify --base <ref> or a range')
  })
})

describe('guards version', () => {
  it('prints the tag the binary was built with', async () => {
    const result = await runCli(scratchDir(), ['version'])

    expect(result.status).toBe(0)
    expect(result.stdout.trim()).toBe(buildTag())
  })

  it('--version prints the name and the tag', async () => {
    const result = await runCli(scratchDir(), ['--version'])

    expect(result.status).toBe(0)
    expect(result.stdout.trim()).toBe(`guards version ${buildTag()}`)
  })
})
