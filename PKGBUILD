# Maintainer: M4elstr0m <4ft3rL1fe@proton.me>
pkgname=gophoner
pkgver=1.0.0
pkgrel=1
pkgdesc="Check if a phone number is registered on popular apps and websites"
arch=('x86_64' 'aarch64')
url="https://github.com/M4elstr0m/gophoner"
license=('custom')
depends=('glibc')
makedepends=('go')
source=("$pkgname-$pkgver.tar.gz::https://github.com/M4elstr0m/gophoner/archive/refs/tags/v$pkgver.tar.gz")
sha256sums=('a515e13ae84b62face323858dd3c0e25d35a799e673855ac3220a634eb9748d1')

build() {
  cd "$pkgname-$pkgver"
  export CGO_ENABLED=0
  export GOFLAGS="-mod=readonly -modcacherw -trimpath"
  go build -ldflags "-s -w -X github.com/M4elstr0m/gophoner/internal/version.Version=v$pkgver" -o "$pkgname" ./cmd/gophoner
}

package() {
  cd "$pkgname-$pkgver"
  install -Dm755 "$pkgname" "$pkgdir/usr/bin/$pkgname"
  install -Dm644 LICENSE "$pkgdir/usr/share/licenses/$pkgname/LICENSE"
}
