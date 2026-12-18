import { beforeEach, describe, expect, it, vi } from 'vitest'
import { generate } from '../redeem'

const { post } = vi.hoisted(() => ({ post: vi.fn() }))
vi.mock('../../client', () => ({ apiClient: { post } }))

describe('admin redeem code generation', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    post.mockResolvedValue({ data: [] })
  })

  it.each([10, 0])('sends the configured invitation max_uses value (%s)', async (maxUses) => {
    await generate(1, 'invitation', 0, undefined, undefined, undefined, maxUses)

    expect(post).toHaveBeenCalledWith('/admin/redeem-codes/generate', {
      count: 1,
      type: 'invitation',
      value: 0,
      max_uses: maxUses
    })
  })

  it('sends an absolute custom expiration timestamp when supplied', async () => {
    const expiresAt = '2026-02-08T12:00:00.000Z'
    await generate(1, 'invitation', 0, undefined, undefined, 7, 10, expiresAt)

    expect(post).toHaveBeenCalledWith('/admin/redeem-codes/generate', {
      count: 1,
      type: 'invitation',
      value: 0,
      max_uses: 10,
      expires_at: expiresAt
    })
  })

  it('normalizes max_uses to a non-negative integer', async () => {
    await generate(1, 'invitation', 0, undefined, undefined, undefined, 3.8)

    expect(post).toHaveBeenCalledWith('/admin/redeem-codes/generate', {
      count: 1,
      type: 'invitation',
      value: 0,
      max_uses: 3
    })
  })
})
