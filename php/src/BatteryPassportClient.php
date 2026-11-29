<?php

namespace Zymeup\SDK;

/**
 * Battery Passport（电池数字护照）客户端。
 * Change: compliance-battery-followups-closure
 *
 * payload 使用数组透传，不为 Annex XIII 71 项写死类型。
 * 角色：manufacturer（型号/单体/记录/注册）、importer（注册/事件/附件）、
 * distributor（只读核验），由后端按租户类型推导。
 */
class BatteryPassportClient
{
    private ZymeupClient $client;

    public function __construct(ZymeupClient $client)
    {
        $this->client = $client;
    }

    // ---- Models ----

    public function listModels(?string $category = null): array
    {
        $q = $category !== null && $category !== '' ? '?category=' . rawurlencode($category) : '';
        return $this->client->request('GET', '/api/v1/battery-passport/models' . $q);
    }

    public function createModel(array $data): array
    {
        return $this->client->request('POST', '/api/v1/battery-passport/models', $data);
    }

    // ---- Units ----

    public function listUnits(?string $category = null): array
    {
        $q = $category !== null && $category !== '' ? '?category=' . rawurlencode($category) : '';
        return $this->client->request('GET', '/api/v1/battery-passport/units' . $q);
    }

    public function createUnit(array $data): array
    {
        return $this->client->request('POST', '/api/v1/battery-passport/units', $data);
    }

    public function getUnit(string $ubi): array
    {
        return $this->client->request('GET', '/api/v1/battery-passport/units/' . rawurlencode($ubi));
    }

    // ---- DPP records ----

    public function submitRecord(string $ubi, array $data): array
    {
        return $this->client->request(
            'POST',
            '/api/v1/battery-passport/units/' . rawurlencode($ubi) . '/records',
            $data
        );
    }

    // ---- Registry ----

    public function register(string $ubi, array $data): array
    {
        return $this->client->request(
            'POST',
            '/api/v1/battery-passport/units/' . rawurlencode($ubi) . '/register',
            $data
        );
    }

    // ---- Lifecycle events ----

    public function listEvents(string $ubi): array
    {
        return $this->client->request('GET', '/api/v1/battery-passport/units/' . rawurlencode($ubi) . '/events');
    }

    public function createEvent(string $ubi, array $data): array
    {
        return $this->client->request(
            'POST',
            '/api/v1/battery-passport/units/' . rawurlencode($ubi) . '/events',
            $data
        );
    }

    // ---- Field definitions ----

    public function listFieldDefinitions(string $category): array
    {
        return $this->client->request(
            'GET',
            '/api/v1/battery-passport/field-definitions?category=' . rawurlencode($category)
        );
    }

    // ---- Attachments（multipart）----

    public function uploadAttachment(string $ubi, string $filePath, ?string $fieldKey = null): array
    {
        $url = $this->client->getBaseUrl() . '/api/v1/battery-passport/units/' . rawurlencode($ubi) . '/attachments';
        $ch = curl_init($url);
        $fields = ['file' => new \CURLFile($filePath)];
        if ($fieldKey !== null && $fieldKey !== '') {
            $fields['field_key'] = $fieldKey;
        }
        curl_setopt($ch, CURLOPT_POST, true);
        curl_setopt($ch, CURLOPT_HTTPHEADER, [
            'Authorization: Bearer ' . $this->client->getApiKey(),
        ]);
        curl_setopt($ch, CURLOPT_POSTFIELDS, $fields);
        curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
        $response = curl_exec($ch);
        curl_close($ch);
        if ($response === false) {
            throw new \RuntimeException('Upload failed');
        }
        $decoded = json_decode($response, true);
        if (json_last_error() !== JSON_ERROR_NONE) {
            throw new \RuntimeException('Invalid response');
        }
        return $decoded;
    }
}
