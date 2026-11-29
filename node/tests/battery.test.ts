import { describe, it, expect, beforeAll, afterAll, beforeEach } from 'vitest'
import http from 'node:http'
import { BatteryPassportClient } from '../src/battery'

// 本地 capture server：断言 battery 模块的路径、方法与 multipart。
// Change: compliance-battery-followups-closure
describe('BatteryPassportClient', () => {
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
                        res.end(JSON.stringify({ code: 0, data: { url: 'https://cdn.example.com/a.pdf' } }))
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
        new BatteryPassportClient({ baseUrl: `http://127.0.0.1:${port}`, token: 'test-token' })

    it('submitRecord() posts to /units/:ubi/records with payload passthrough', async () => {
        await client().submitRecord('UBI-IND-MFG-ABC123', {
            unit_id: 'unit-1',
            category: 'industrial',
            visibility: 'public',
            payload: { rated_capacity_ah: 100 },
        })

        expect(captured).not.toBeNull()
        expect(captured!.method).toBe('POST')
        expect(captured!.url).toBe('/api/v1/battery-passport/units/UBI-IND-MFG-ABC123/records')
        const body = JSON.parse(captured!.body.toString('utf8'))
        expect(body.unit_id).toBe('unit-1')
        expect(body.payload.rated_capacity_ah).toBe(100)
    })

    it('uploadAttachment() sends multipart with file and field_key', async () => {
        const file = new File(['%PDF-1.4'], 'a.pdf', { type: 'application/pdf' })
        await client().uploadAttachment('UBI-IND-MFG-ABC123', file, 'dismantling_info_url')

        expect(captured!.method).toBe('POST')
        expect(captured!.url).toBe('/api/v1/battery-passport/units/UBI-IND-MFG-ABC123/attachments')
        expect(String(captured!.headers['content-type'])).toContain('multipart/form-data')
        const text = captured!.body.toString('utf8')
        expect(text).toContain('dismantling_info_url')
        expect(text).toContain('filename="a.pdf"')
    })

    it('listFieldDefinitions() passes category query', async () => {
        await client().listFieldDefinitions('ev')
        expect(captured!.url).toBe('/api/v1/battery-passport/field-definitions?category=ev')
    })

    it('listEvents() uses GET on events path', async () => {
        await client().listEvents('UBI-IND-MFG-ABC123')
        expect(captured!.method).toBe('GET')
        expect(captured!.url).toBe('/api/v1/battery-passport/units/UBI-IND-MFG-ABC123/events')
    })
})
