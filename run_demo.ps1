# Servisleri başlatır ve örnek bir kısa bağlantı oluşturur.

docker info 2>$null | Out-Null
if ($LASTEXITCODE -ne 0) {
    Write-Host "Docker çalışmıyor. Docker Desktop'ı başlatıp yeniden deneyin." -ForegroundColor Red
    exit 1
}

Write-Host "Servisler başlatılıyor. İlk seferde birkaç dakika sürebilir."
docker compose up -d --build --wait
if ($LASTEXITCODE -ne 0) {
    Write-Host "Servisler başlatılamadı. Ayrıntılar için: docker compose logs" -ForegroundColor Red
    exit 1
}

$body = @{ url = "https://github.com/MehmetEminHakkoymaz/url-shortener" } | ConvertTo-Json
$link = (Invoke-RestMethod -Uri "http://localhost:8080/shorten" -Method Post -Body $body -ContentType "application/json").short_url
$code = $link.Split("/")[-1]

Write-Host "Kısa bağlantı: $link" -ForegroundColor Green
Write-Host "İstatistikler: http://localhost:8080/stats/$code"
Write-Host "Prometheus:    http://localhost:9090"
Write-Host "Durdurmak için: docker compose down"
