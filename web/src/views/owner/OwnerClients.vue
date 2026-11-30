<template>
  <SamsungCard
    title="Все клиенты"
    subtitle="Кросс-админский список всех устройств. Клик по строке ведёт в карточку клиента."
  >
    <p v-if="loadError" class="state-error">{{ loadError }}</p>
    <SamsungSectionLoader v-else-if="!loaded" />
    <OneuiInput
      v-model="query"
      type="search"
      label="Поиск клиентов"
      placeholder="Имя, ID, владелец, устройство или версия"
      class="mt-4"
    />

    <table v-if="loaded && !loadError && clients.length" class="admin-table">
      <thead>
        <tr>
          <th>Имя</th>
          <th>Владелец</th>
          <th>Устройство</th>
          <th>OS · WINGS V</th>
          <th>Статус</th>
          <th>Последний контакт</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="c in clients" :key="c.id" class="admin-row" @click="openClient(c.id)">
          <td data-label="Имя">
            <div>
              <router-link
                class="admin-row-name"
                :to="{ name: 'admin-client-detail', params: { id: c.id } }"
                @click.stop
                >{{ c.name || c.id }}</router-link
              >
              <div class="admin-muted">
                <code class="admin-mono">{{ c.id }}</code>
              </div>
            </div>
          </td>
          <td data-label="Владелец">
            <div class="owner-cell">
              <img class="owner-cell-avatar" :src="ownerAvatarUrl(c)" :alt="`Аватар ${c.owner_username}`" />
              <span>{{ c.owner_username }}</span>
            </div>
          </td>
          <td data-label="Устройство">{{ c.device_model || '—' }}</td>
          <td data-label="OS · WINGS V">{{ c.os_version || '—' }} · {{ c.app_version || '—' }}</td>
          <td data-label="Статус">
            <SamsungPill :variant="c.online ? 'online' : 'offline'">
              {{ c.online ? 'Онлайн' : 'Оффлайн' }}
            </SamsungPill>
          </td>
          <td data-label="Последний контакт">{{ formatTs(c.last_seen_at) }}</td>
        </tr>
      </tbody>
    </table>

    <p v-else-if="loaded && !loadError" class="admin-muted mt-4">
      {{ query.trim() ? 'Клиенты не найдены.' : 'Клиентов пока нет.' }}
    </p>

    <SamsungPager v-if="loaded && !loadError" v-model:page="page" :total="total" :per-page="perPage" />
  </SamsungCard>
</template>

<script setup>
import OneuiInput from '@/components/controls/OneuiInput.vue';
import SamsungPager from '@/components/controls/SamsungPager.vue';
import { onMounted, onBeforeUnmount, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { avatarUrlFor } from '@/stores/auth.js';
import SamsungCard from '@/components/layout/SamsungCard.vue';
import SamsungPill from '@/components/layout/SamsungPill.vue';
import SamsungSectionLoader from '@/components/layout/SamsungSectionLoader.vue';

function ownerAvatarUrl(client) {
  return avatarUrlFor({ id: client.owner_admin_id, avatar_version: client.owner_avatar_version });
}

const router = useRouter();
const clients = ref([]);
const total = ref(0);
const page = ref(1);
const perPage = 50;
const loaded = ref(false);
const loadError = ref('');
const query = ref('');
let controller;
let searchTimer;

async function load() {
  clearTimeout(searchTimer);
  controller?.abort();
  const request = new AbortController();
  controller = request;
  loaded.value = false;
  loadError.value = '';
  try {
    const params = new URLSearchParams({
      limit: String(perPage),
      offset: String((page.value - 1) * perPage),
      q: query.value.trim(),
    });
    const res = await fetch(`/api/owner/clients?${params}`, {
      credentials: 'include',
      signal: request.signal,
    });
    if (!res.ok) throw new Error(await res.text());
    const body = await res.json();
    if (request.signal.aborted) return;
    clients.value = body.clients || [];
    total.value = Number(body.total || 0);
    const lastPage = Math.max(1, Math.ceil(total.value / perPage));
    if (page.value > lastPage) page.value = lastPage;
  } catch (err) {
    if (request.signal.aborted) return;
    loadError.value = err.message;
  } finally {
    if (!request.signal.aborted) loaded.value = true;
  }
}

function openClient(id) {
  router.push({ name: 'admin-client-detail', params: { id } });
}

function formatTs(iso) {
  if (!iso || iso.startsWith('1970')) return '—';
  try {
    return new Date(iso).toLocaleString('ru-RU');
  } catch {
    return iso;
  }
}

watch(page, load);
watch(query, () => {
  controller?.abort();
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    if (page.value !== 1) page.value = 1;
    else load();
  }, 250);
});
onBeforeUnmount(() => {
  clearTimeout(searchTimer);
  controller?.abort();
});

onMounted(load);
</script>

<style scoped>
.owner-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.owner-cell-avatar {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  object-fit: cover;
  flex-shrink: 0;
  background: var(--samsung-surface-elevated, #2a3140);
}
</style>
