import { beforeEach, describe, expect, it, vi } from 'vitest'
import { exportCodes, list } from '../redeem'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('../../client', () => ({ apiClient: { get } }))

describe('admin redeem source filters', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    get.mockResolvedValue({ data: { items: [], total: 0, page: 1, page_size: 20, pages: 0 } })
  })

  it('sends source=payment to the paginated list endpoint without a type filter', async () => {
    await list(2, 25, { source: 'payment', search: 'PAY-' })

    expect(get).toHaveBeenCalledWith('/admin/redeem-codes', {
      params: {
        page: 2,
        page_size: 25,
        source: 'payment',
        search: 'PAY-'
      },
      signal: undefined
    })
  })

  it('sends exclude_source=payment when listing a normal type tab', async () => {
    await list(1, 20, { type: 'balance', exclude_source: 'payment' })

    expect(get).toHaveBeenCalledWith('/admin/redeem-codes', {
      params: {
        page: 1,
        page_size: 20,
        type: 'balance',
        exclude_source: 'payment'
      },
      signal: undefined
    })
  })

  it('sends exclude_source=payment when exporting a normal type tab', async () => {
    const blob = new Blob(['id,code\\n'])
    get.mockResolvedValueOnce({ data: blob })

    expect(await exportCodes({ type: 'balance', exclude_source: 'payment', status: 'used' })).toBe(blob)
    expect(get).toHaveBeenCalledWith('/admin/redeem-codes/export', {
      params: { type: 'balance', exclude_source: 'payment', status: 'used' },
      responseType: 'blob'
    })
  })

  it('sends source=payment when exporting the current source tab', async () => {
    const blob = new Blob(['id,code\n'])
    get.mockResolvedValueOnce({ data: blob })

    expect(await exportCodes({ source: 'payment', status: 'used' })).toBe(blob)
    expect(get).toHaveBeenCalledWith('/admin/redeem-codes/export', {
      params: { source: 'payment', status: 'used' },
      responseType: 'blob'
    })
  })
})
