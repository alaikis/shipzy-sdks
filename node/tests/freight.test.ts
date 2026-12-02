import { describe, it, expect, beforeAll, afterAll, beforeEach } from 'vitest'
import http from 'node:http'
import { FreightClient } from '../src/freight'

// 本地 capture server：断言 freight 模块的路径、方法与请求体。
// Change: freight-tracking-phase1
describe('FreightClient', () => {
    let server: http.Server
    let port: number
    let captured: { method?: string; url?: string; headers: http.IncomingHttpHeaders; body: Buffer } | null = null

    beforeAll(
        () =>
            new Promise<void>((resolve) => {
                server = http.createServer((req, res) => {
                    const chunks: Buffer[] = []
                    req.on('data', (c: Buffer) => chunks.push(c))
                    req.on('end', () => {
                        captured = {
                            method: req.method,
                            url: req.url,
                            headers: req.headers,
                            body: Buffer.concat(chunks),
                        }
                        res.writeHead(200, { 'content-type': 'application/json' })
                        res.end(JSON.stringify({ code: 0, data: {} }))
                    })
                })
                server.listen(0, '127.0.0.1', () => {
                    port = (server.address() as any).port
                    resolve()
                })
            }),
    )

    afterAll(
        () =>
            new Promise<void>((resolve) => {
                server.close(() => resolve())
            }),
    )

    beforeEach(() => {
        captured = null
    })

    const client = () =>
        new FreightClient({ baseUrl: `http://127.0.0.1:${port}`, token: 'test-token' })

    it('list() maps pagination and filters into the query string', async () => {
        await client().list({ page: 2, pageSize: 50, mode: 'ocean', status: 'in_transit', keyword: 'ABC' })

        expect(captured).not.toBeNull()
        expect(captured!.method).toBe('GET')
        expect(captured!.url).toBe(
            '/api/v1/shipment/freight/list?page=2&page_size=50&mode=ocean&status=in_transit&keyword=ABC'
        )
    })

    it('get() uses the detail endpoint with an encoded id', async () => {
        await client().get('frt 1')

        expect(captured!.method).toBe('GET')
        expect(captured!.url).toBe('/api/v1/shipment/freight/detail?id=frt%201')
    })

    it('create() posts the payload to the create endpoint', async () => {
        await client().create({
            mode: 'air',
            master_doc_no: 'MAWB-001',
            origin_code: 'AMS',
            destination_code: 'JFK',
            metadata: { source: 'test' },
        })

        expect(captured!.method).toBe('POST')
        expect(captured!.url).toBe('/api/v1/shipment/freight/create')
        const body = JSON.parse(captured!.body.toString('utf8'))
        expect(body.mode).toBe('air')
        expect(body.master_doc_no).toBe('MAWB-001')
        expect(body.metadata).toEqual({ source: 'test' })
    })

    it('cancel() posts the id to the cancel endpoint', async () => {
        await client().cancel('frt-1')

        expect(captured!.method).toBe('POST')
        expect(captured!.url).toBe('/api/v1/shipment/freight/cancel')
        expect(JSON.parse(captured!.body.toString('utf8'))).toEqual({ id: 'frt-1' })
    })

    it('events() uses GET on the events endpoint', async () => {
        await client().events('frt-1')

        expect(captured!.method).toBe('GET')
        expect(captured!.url).toBe('/api/v1/shipment/freight/events?id=frt-1')
    })
})
