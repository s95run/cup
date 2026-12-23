<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useSession } from "./stores/session";

const session = useSession();
const dark = ref(document.documentElement.classList.contains("dark"));
const menuOpen = ref(false);

const FALLBACK_AVATAR = "https://s95.ru/images/person.jpg";
const displayName = computed(() => session.user?.name?.trim() || "Профиль");
const avatarURL = computed(() => session.user?.avatar_url?.trim() || FALLBACK_AVATAR);

onMounted(() => {
  if (!session.loaded) session.load().catch(() => {
    session.loaded = true;
  });
  document.addEventListener("click", closeMenuOnOutside);
});

onUnmounted(() => {
  document.removeEventListener("click", closeMenuOnOutside);
});

function closeMenuOnOutside(event: MouseEvent) {
  const target = event.target as HTMLElement | null;
  if (!target?.closest("[data-user-menu]")) menuOpen.value = false;
}

function toggleTheme() {
  dark.value = !dark.value;
  document.documentElement.classList.toggle("dark", dark.value);
  localStorage.setItem("cup-theme", dark.value ? "dark" : "light");
}

async function logout() {
  menuOpen.value = false;
  await session.logout();
}

function onAvatarError(event: Event) {
  const img = event.target as HTMLImageElement | null;
  if (img && img.src !== FALLBACK_AVATAR) img.src = FALLBACK_AVATAR;
}
</script>

<template>
  <div class="min-h-screen bg-canvas text-ink">
    <header class="border-b border-white/10 bg-nav text-nav-fg">
      <div class="page-container flex h-14 items-center justify-between gap-3">
        <router-link to="/" class="flex items-center gap-1 sm:gap-2 font-display text-sm sm:text-lg text-nav-fg no-underline">
          <img src="/logo.png" alt="" width="32" height="32" class="hidden min-[360px]:block h-8 w-8 rounded-md" />
          <span>Кубок С95</span>
        </router-link>
        <nav class="flex items-center gap-2 text-sm">
          <router-link v-if="session.user" to="/team" class="text-nav-fg"><span class="hidden sm:inline">Моя команда</span><span class="sm:hidden">Команда</span></router-link>
          <button
            type="button"
            class="inline-flex h-9 w-9 items-center justify-center rounded-md text-nav-fg hover:bg-white/10"
            :aria-label="dark ? 'Включить светлую тему' : 'Включить тёмную тему'"
            @click="toggleTheme"
          >
            <svg v-if="dark" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" class="h-5 w-5" aria-hidden="true">
              <circle cx="12" cy="12" r="4" />
              <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
            </svg>
            <svg v-else xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" class="h-5 w-5" aria-hidden="true">
              <path d="M21 14.5A8.5 8.5 0 0 1 9.5 3 7 7 0 1 0 21 14.5z" />
            </svg>
          </button>

          <a v-if="!session.user" href="/api/v1/auth/s95/login" class="text-nav-fg no-underline hover:underline">Войти</a>

          <div v-else class="relative" data-user-menu>
            <button
              type="button"
              class="inline-flex size-10 items-center justify-center rounded-full leading-none hover:bg-white/10"
              :aria-expanded="menuOpen"
              aria-haspopup="menu"
              :aria-label="displayName"
              @click="menuOpen = !menuOpen"
            >
              <img
                :src="avatarURL"
                :alt="displayName"
                width="36"
                height="36"
                class="h-9 w-9 rounded-full border-2 border-line object-cover"
                @error="onAvatarError"
              />
            </button>
            <div
              v-if="menuOpen"
              role="menu"
              class="absolute right-0 z-20 mt-1 min-w-[10rem] rounded-md border border-line bg-surface py-1 text-ink shadow-lg"
            >
              <router-link
                to="/team"
                role="menuitem"
                class="block px-3 py-2 text-sm no-underline hover:bg-surface-elevated"
                @click="menuOpen = false"
              >
                Команда
              </router-link>
              <router-link
                v-if="session.user.role === 'admin'"
                to="/admin"
                role="menuitem"
                class="block px-3 py-2 text-sm no-underline hover:bg-surface-elevated"
                @click="menuOpen = false"
              >
                Админ
              </router-link>
              <button type="button" role="menuitem" class="block w-full px-3 py-2 text-left text-sm hover:bg-surface-elevated" @click="logout">
                Выйти
              </button>
            </div>
          </div>
        </nav>
      </div>
    </header>
    <main class="page-container py-8">
      <router-view />
    </main>
  </div>
</template>
