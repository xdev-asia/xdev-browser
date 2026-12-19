<template>
  <div class="connect">
    <div class="window">
      <!-- xDev Browser: ô mật khẩu thật. `window.prompt` bị nhiều trình duyệt nhúng chặn ("prompt() is not
           supported"), và khi đó trang chỉ còn màu đen. -->
      <form class="xdev-login" v-if="!connecting" @submit.stop.prevent="login">
        <label for="xdev-live-password">xDev Browser — mật khẩu live view / live view password</label>
        <input
          id="xdev-live-password"
          type="password"
          v-model="password"
          autocomplete="current-password"
          autofocus
        />
        <button type="submit" :disabled="!password">Đăng nhập / Sign in</button>
      </form>
      <div class="loader" v-if="connecting">
        <img src="../assets/images/logo.svg" alt="loading" aria-hidden="true" class="kernel-logo" />
        <div class="loading-bar">
          <div class="loading-bar-fill"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
  .connect {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba($color: $background-floating, $alpha: 0.8);

    display: flex;
    justify-content: center;
    align-items: center;

    .window {
      .logo {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        cursor: pointer;

        img {
          height: 90px;
          margin-right: 10px;
        }

        span {
          font-size: 30px;
          line-height: 56px;

          b {
            font-weight: 900;
          }
        }
      }

      .xdev-login {
        display: flex;
        flex-direction: column;
        gap: 12px;
        width: 320px;
        padding: 24px;
        border-radius: 8px;
        background: $background-secondary;
        color: $text-normal;

        label {
          font-size: 14px;
        }

        input {
          padding: 8px 10px;
          border: 1px solid rgba(255, 255, 255, 0.24);
          border-radius: 4px;
          background: $background-tertiary;
          color: $text-normal;
          font-size: 14px;
        }

        input:focus-visible,
        button:focus-visible {
          outline: 2px solid $style-primary;
          outline-offset: 2px;
        }

        button {
          padding: 8px 10px;
          border: none;
          border-radius: 4px;
          background: $style-primary;
          color: #fff;
          font-weight: 600;
          cursor: pointer;
        }

        button:disabled {
          opacity: 0.5;
          cursor: not-allowed;
        }
      }

      .loader {
        position: relative;
        margin: 0 auto;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 20px;

        .kernel-logo {
          width: 90px;
          height: 90px;
        }

        .loading-bar {
          width: 128px;
          height: 1px;
          background: rgba(255, 255, 255, 0.12);
          overflow: hidden;
        }

        .loading-bar-fill {
          width: 40%;
          height: 100%;
          background: rgba(255, 255, 255, 0.85);
          animation: kernel-bar-slide 1.2s ease-in-out infinite;
        }
      }
    }
  }

  @keyframes kernel-bar-slide {
    0% {
      transform: translateX(-100%);
    }
    100% {
      transform: translateX(350%);
    }
  }
</style>

<script lang="ts">
  import { Component, Vue } from 'vue-property-decorator'

  @Component({ name: 'neko-connect' })
  export default class extends Vue {
    private autoPassword: string | null = new URL(location.href).searchParams.get('pwd')

    private displayname: string = ''
    private password: string = ''

    mounted() {
      // auto-password fill
      let password = this.$accessor.password
      if (this.autoPassword !== null) {
        this.removeUrlParam('pwd')
        password = this.autoPassword
      }

      // auto-user fill
      let displayname = this.$accessor.displayname
      const usr = new URL(location.href).searchParams.get('usr')
      if (usr) {
        this.removeUrlParam('usr')
        displayname = this.$accessor.displayname || usr
      }

      // xDev Browser: upstream tự đăng nhập bằng mật khẩu cứng 'admin', tức ai mở được cổng live view
      // là điều khiển được trình duyệt đã đăng nhập. Ở đây mật khẩu lấy từ `?pwd=` hoặc hỏi người dùng,
      // khớp với NEKO_MEMBER_MULTIUSER_ADMIN_PASSWORD đặt lúc chạy container.
      // Không có `?pwd=` thì KHÔNG tự đăng nhập: để form ở trên hiện ra cho người dùng nhập.
      if (password) {
        this.$accessor.login({ displayname: displayname || 'xdev', password })
      }
      this.autoPassword = null
    }

    get connecting() {
      return this.$accessor.connecting
    }

    removeUrlParam(param: string) {
      let url = document.location.href
      let urlparts = url.split('?')

      if (urlparts.length >= 2) {
        let urlBase = urlparts.shift()
        let queryString = urlparts.join('?')

        let prefix = encodeURIComponent(param) + '='
        let pars = queryString.split(/[&;]/g)
        for (let i = pars.length; i-- > 0; ) {
          if (pars[i].lastIndexOf(prefix, 0) !== -1) {
            pars.splice(i, 1)
          }
        }

        url = urlBase + (pars.length > 0 ? '?' + pars.join('&') : '')
        window.history.pushState('', document.title, url)
      }
    }

    login() {
      let password = this.password
      if (this.autoPassword !== null) {
        password = this.autoPassword
      }

      if (!password) return
      this.$accessor.login({ displayname: this.displayname || 'xdev', password })
      this.autoPassword = null
    }

    about() {
      this.$accessor.client.toggleAbout()
    }
  }
</script>
