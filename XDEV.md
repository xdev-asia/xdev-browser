# xDev Browser

Fork của [kernel/kernel-images](https://github.com/kernel/kernel-images) (Apache-2.0), dùng làm trình duyệt
có người đăng nhập sẵn cho xDev Agentic Studio — chủ yếu để đăng bài lên trang Facebook cá nhân, nơi
Graph API không cho đăng.

Chỉ dùng image `images/chromium-headful`. Studio đưa repo này vào dạng submodule `deploy/xdev-browser`
và dựng service `xdev-browser` trong `compose.yaml` của Studio (profile `browser`).

## Khác upstream

Sửa mã nguồn:

- `images/chromium-headful/client/src/components/connect.vue`: upstream tự đăng nhập live view bằng
  mật khẩu cứng `admin`. Fork hiện ô mật khẩu ngay trong trang (hoặc lấy từ `?pwd=`). Không dùng
  `window.prompt`: trình duyệt nhúng chặn nó ("prompt() is not supported") và trang chỉ còn màu đen.
- `images/chromium-headful/client/public/index.html`: tiêu đề "xDev Browser".
- `images/chromium-headful/supervisor/services/neko.conf`: neko không chạy khi
  `NEKO_MEMBER_MULTIUSER_ADMIN_PASSWORD` trống hoặc bằng `admin` (biến rỗng làm neko rơi về `admin`).

Còn lại nằm ở cách Studio chạy image:

| Upstream (`run-docker.sh`) | xDev Browser (compose của Studio) | Lý do |
|---|---|---|
| `--privileged` | `cap_drop: ALL` + `SYS_ADMIN, SYS_CHROOT, CHOWN, DAC_OVERRIDE, FOWNER, SETUID, SETGID, KILL` | Đủ cho sandbox Chromium và supervisord; thiếu `SYS_CHROOT` thì zygote chết. |
| Publish `9222` (CDP) và `444→10001` (API) | Không publish; API chỉ trong mạng docker `browser` (internal) | API chạy được mã tuỳ ý (`/process/exec`, `/playwright/execute`). |
| Live view neko mật khẩu admin `admin` | Mật khẩu ngẫu nhiên qua `NEKO_MEMBER_MULTIUSER_ADMIN_PASSWORD`, cổng chỉ bind `127.0.0.1` | Live view điều khiển được trình duyệt đã đăng nhập. |
| `--remote-allow-origins=*` | Bỏ | Cờ này cho trang web trong chính trình duyệt mở websocket CDP tới `localhost:9222`. |
| Profile trong container | Volume `xdev_browser_profile` ở `/home/kernel/user-data` | Giữ phiên đăng nhập qua restart. |

Telemetry trình duyệt chỉ gửi ra ngoài khi đặt `BTEL_OTLP_ENDPOINT`; Studio không đặt biến đó.

## Giới hạn cố ý

Studio không nhập mật khẩu hay 2FA, không vượt checkpoint hay CAPTCHA, và không bật chế độ né phát
hiện bot. Người dùng tự đăng nhập qua live view; gặp checkpoint thì bài đăng dừng và báo lỗi.

## Build

```bash
docker compose --profile browser build xdev-browser
```

Image build theo kiến trúc máy (`linux/arm64` trên Apple Silicon, Chrome for Testing có bản
`linux-arm64`).
