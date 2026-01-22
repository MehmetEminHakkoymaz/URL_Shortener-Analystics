Write-Host "🚀 URL Kısaltıcı Başlatılıyor..." -ForegroundColor Cyan

# 1. Docker Kontrolü
Write-Host "🔍 Docker kontrol ediliyor..."
docker info > $null 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ HATA: Docker çalışmıyor veya erişilemiyor!" -ForegroundColor Red
    Write-Host "👉 Lütfen Docker Desktop uygulamasını başlatın ve 'Engine running' olduğunda bu scripti tekrar çalıştırın." -ForegroundColor Yellow
    exit 1
}

# 2. Sistemi Ayağa Kaldır
Write-Host "📦 Konteynerler derleniyor ve başlatılıyor (Bu işlem ilk seferde biraz sürebilir)..." -ForegroundColor Yellow
docker-compose up -d --build

if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Docker Compose hatası!" -ForegroundColor Red
    exit 1
}

Write-Host "✅ Sistem başarıyla ayağa kalktı!" -ForegroundColor Green
Write-Host "⏳ Servislerin tam olarak hazır olması için 5 saniye bekleniyor..."
Start-Sleep -Seconds 5

# 3. Test İsteği (Demo)
$targetUrl = "https://github.com/mehak/url-shortener-demo"
Write-Host "🧪 Test: '$targetUrl' kısaltılıyor..." -ForegroundColor Yellow

try {
    $body = @{ url = $targetUrl } | ConvertTo-Json
    $response = Invoke-RestMethod -Uri "http://localhost:8080/shorten" -Method Post -Body $body -ContentType "application/json"
    
    $shortUrl = $response.short_url
    Write-Host "`n🎉 BAŞARILI! Linkin hazır:" -ForegroundColor Green
    Write-Host "🔗 $shortUrl" -ForegroundColor Cyan -BackgroundColor Black
    
    Write-Host "`nℹ️  Bu linki tarayıcında açarsan GitHub'a yönleneceksin."
    Write-Host "📊 Metrikler için: http://localhost:9090"
} catch {
    Write-Host "⚠️ Test isteği başarısız oldu. Servis henüz tam başlamamış olabilir." -ForegroundColor Red
    Write-Host "Hata Detayı: $_"
}

Write-Host "`n👋 Çıkış yapmak ve sistemi durdurmak için 'docker-compose down' komutunu kullanabilirsin." -ForegroundColor Gray
