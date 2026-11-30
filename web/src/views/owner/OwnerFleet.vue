<template>
  <section class="surface-card">
    <div class="federation-live-head">
      <h2 class="section-title">Флот</h2>
      <span v-if="fleet.config_version" class="admin-pill is-info">конфиг {{ fleet.config_version }}</span>
    </div>
    <p class="body-copy body-copy-wide">Какие сборки несут все ноды сразу. Версии берутся из релизов нашего форка.</p>
    <p v-if="loadError" class="state-error mt-3">{{ loadError }}</p>

    <div class="form-grid mt-5">
      <label class="input-field">
        <span class="field-label">Сборка Xray</span>
        <select v-model="selectedXray" class="fleet-select">
          <option value="">не менять</option>
          <option v-for="r in xrayReleases" :key="r.tag" :value="r.tag" :disabled="!r.asset_url">
            {{ r.tag }}{{ r.prerelease ? ' (pre)' : '' }}{{ r.asset_url ? '' : ' - нет сборки под linux' }}
          </option>
        </select>
      </label>
      <label class="input-field">
        <span class="field-label">Сборка VK TURN</span>
        <select v-model="selectedVktp" class="fleet-select">
          <option value="">не менять</option>
          <option v-for="r in vktpReleases" :key="r.tag" :value="r.tag" :disabled="!r.asset_url">
            {{ r.tag }}{{ r.prerelease ? ' (pre)' : '' }}{{ r.asset_url ? '' : ' - нет сборки под linux' }}
          </option>
        </select>
      </label>
      <!-- При автовыборе поле прячется: голова держит dest сама и перепишет
           всё, что сюда вписали, - показывать редактируемое поле значит врать -->
      <OneuiInput
        v-if="!fleet.auto_dest"
        v-model.trim="fleet.reality_dest"
        label="REALITY dest"
        placeholder="www.microsoft.com:443"
      />
    </div>

    <div class="fleet-toggles mt-4">
      <label class="fleet-toggle">
        <OneuiSwitch v-model="fleet.auto_upgrade" />
        <span>
          <span class="fleet-toggle-name">Обновляться самим</span>
          <span class="fleet-toggle-hint">
            Нода поставит новую сборку сразу. Перезапуск рвёт живые соединения, включая клиентов самого донора.
          </span>
        </span>
      </label>
      <label class="fleet-toggle">
        <OneuiSwitch v-model="fleet.post_quantum" />
        <span>
          <span class="fleet-toggle-name">ML-DSA-65 поверх REALITY</span>
          <span class="fleet-toggle-hint"
            >Помещается не в каждый заимствованный хендшейк - проверяйте после смены dest.</span
          >
        </span>
      </label>
      <label class="fleet-toggle">
        <OneuiSwitch v-model="fleet.auto_dest" />
        <span>
          <span class="fleet-toggle-name">Выбирать dest автоматически</span>
          <span class="fleet-toggle-hint">
            Каждая нода берёт свою цель из пула проверенных<template v-if="fleet.dest_pool_size">
              - сейчас в нём {{ fleet.dest_pool_size }}</template
            >. Выключите, чтобы вписать свой.
          </span>
        </span>
      </label>
    </div>

    <label class="input-field mt-5">
      <span class="field-label">VK-ссылки для раздачи</span>
      <textarea
        v-model="vkLinksText"
        class="fleet-links"
        rows="5"
        spellcheck="false"
        placeholder="https://vk.com/call/join/..."
      ></textarea>
      <span class="fleet-toggle-hint"
        >По одной в строке. Уезжают приложению вместе с конфигом и складываются к тем, что у него уже есть.</span
      >
    </label>

    <div class="actions-row">
      <SamsungButton :busy="saving" @click="save">
        <template #icon><Save class="button-icon" aria-hidden="true" /></template>
        Применить ко флоту
      </SamsungButton>
      <SamsungButton variant="ghost" :busy="restarting" @click="restart('xray')">
        <template #icon><RefreshCw class="button-icon" aria-hidden="true" /></template>
        Перезапустить Xray везде
      </SamsungButton>
      <SamsungButton variant="ghost" :busy="restarting" @click="restart('vktp')">
        <template #icon><RefreshCw class="button-icon" aria-hidden="true" /></template>
        Перезапустить VK TURN везде
      </SamsungButton>
    </div>
    <p v-if="notice" class="admin-muted mt-3 text-[13px]">{{ notice }}</p>
  </section>

  <section class="surface-card mt-6">
    <div class="federation-live-head">
      <h2 class="section-title">Ноды федерации</h2>
      <span class="admin-pill" :class="onlineCount ? 'is-online' : 'is-offline'">
        {{ onlineCount }} / {{ nodes.length }} онлайн
      </span>
    </div>
    <p class="body-copy body-copy-wide">Весь флот целиком, включая чужие ноды: свои помечены отдельно.</p>

    <OneuiInput
      v-if="nodes.length"
      v-model="query"
      type="search"
      label="Поиск нод"
      placeholder="Имя, ID, донор или статус"
      class="mt-4"
    />
    <div v-if="total" class="fed-node-list mt-2">
      <div v-for="n in paged" :key="n.id" class="fed-node-row">
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <span class="admin-mono text-[15px]">{{ n.hostname || n.id.slice(0, 8) }}</span>
            <span class="admin-pill" :class="n.online ? 'is-online' : 'is-offline'">
              {{ n.online ? 'онлайн' : 'молчит' }}
            </span>
            <span v-if="n.mine" class="admin-pill is-info">моя</span>
            <span v-else class="admin-muted text-[13px]">{{ n.donor_id }}</span>
          </div>
          <span v-if="n.reason" class="mt-0.5 block truncate text-sm text-wings-muted">{{ n.reason }}</span>
          <span class="mt-1 flex flex-wrap items-center gap-4 text-[13px] text-wings-muted">
            <span class="inline-flex items-center gap-1">
              <ArrowUpDown :size="13" class="shrink-0" aria-hidden="true" />{{ bytes(n.used_bytes) }} из
              {{ bytes(n.declared_budget_bytes) }}
            </span>
            <span v-if="n.offered_ports && n.offered_ports.length" class="inline-flex items-center gap-1">
              <Plug :size="13" class="shrink-0" aria-hidden="true" />{{ n.offered_ports.join(' / ') }}
            </span>
            <span
              v-if="n.reality_dest"
              class="inline-flex min-w-0 max-w-full items-center gap-1"
              title="Чью tls-личность заимствует"
            >
              <Fingerprint :size="13" class="shrink-0" aria-hidden="true" />
              <span class="truncate">{{ n.reality_dest }}</span>
            </span>
            <span v-if="n.arch" class="inline-flex items-center gap-1">
              <Cpu :size="13" class="shrink-0" aria-hidden="true" />{{ n.arch }}
            </span>
            <span class="admin-pill is-offline">{{ n.state }}</span>
          </span>
        </div>
        <div class="fleet-node-actions">
          <SamsungButton variant="ghost" :busy="restarting" @click="restartOne(n, 'xray')">
            <template #icon><RefreshCw class="button-icon" aria-hidden="true" /></template>
            Xray
          </SamsungButton>
          <SamsungButton variant="ghost" :busy="restarting" @click="restartOne(n, 'vktp')">
            <template #icon><RefreshCw class="button-icon" aria-hidden="true" /></template>
            VK TURN
          </SamsungButton>
        </div>
      </div>
    </div>
    <p v-else class="admin-muted mt-4">{{ query.trim() ? 'Ноды не найдены.' : 'Нод пока нет.' }}</p>
    <SamsungPager v-model:page="page" :total="total" :per-page="perPage" />
  </section>
</template>

<script setup>
import { useListPage } from '@/utils/useListPage.js';
import SamsungPager from '@/components/controls/SamsungPager.vue';
import { computed, onMounted, reactive, ref } from 'vue';
import { ArrowUpDown, Cpu, Fingerprint, Plug, RefreshCw, Save } from 'lucide-vue-next';
import { formatBytes } from '@/utils/format';
import SamsungButton from '@/components/layout/SamsungButton.vue';
import OneuiInput from '@/components/controls/OneuiInput.vue';
import OneuiSwitch from '@/components/controls/OneuiSwitch.vue';

const fleet = reactive({
  xray_version: '',
  xray_url: '',
  vktp_version: '',
  vktp_url: '',
  reality_dest: '',
  auto_dest: false,
  post_quantum: false,
  auto_upgrade: false,
  tcp_port: 443,
  xhttp_port: 8443,
  config_version: 0,
  vk_links: [],
});
const xrayReleases = ref([]);
const selectedXray = ref('');
const vktpReleases = ref([]);
const selectedVktp = ref('');
const vkLinksText = ref('');
const loadError = ref('');
const notice = ref('');
const saving = ref(false);
const restarting = ref(false);
const nodes = ref([]);
const { query, page, total, paged, perPage } = useListPage(nodes, (n) => [
  n.id,
  n.hostname,
  n.donor_id,
  n.state,
  n.reality_dest,
  n.online ? 'онлайн' : 'оффлайн',
  n.mine ? 'моя' : '',
]);

const onlineCount = computed(() => nodes.value.filter((n) => n.online).length);
const bytes = (v) => formatBytes(v || 0);

async function loadNodes() {
  try {
    const res = await fetch('/api/admin/fleet/nodes', { credentials: 'include' });
    if (!res.ok) return;
    nodes.value = (await res.json()).nodes || [];
  } catch {
    // Список нод - не повод ломать всю страницу настроек
  }
}

async function restartOne(node, component) {
  restarting.value = true;
  try {
    const res = await fetch('/api/admin/fleet/restart', {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ component, node_id: node.id }),
    });
    if (!res.ok) throw new Error(await errorText(res));
    notice.value = `Команда ушла на ${node.hostname || node.id.slice(0, 8)}.`;
  } catch (err) {
    loadError.value = String(err.message || err);
  } finally {
    restarting.value = false;
  }
}

onMounted(async () => {
  await Promise.all([load(), loadReleases(), loadNodes()]);
});

async function load() {
  try {
    const res = await fetch('/api/admin/fleet', { credentials: 'include' });
    if (!res.ok) throw new Error(await errorText(res));
    Object.assign(fleet, await res.json());
    selectedXray.value = fleet.xray_version || '';
    selectedVktp.value = fleet.vktp_version || '';
    vkLinksText.value = (fleet.vk_links || []).join('\n');
    loadError.value = '';
  } catch (err) {
    loadError.value = String(err.message || err);
  }
}

async function loadReleases() {
  xrayReleases.value = await releasesOf('xray');
  vktpReleases.value = await releasesOf('vktp');
}

async function releasesOf(component) {
  try {
    const res = await fetch(`/api/admin/fleet/releases?component=${component}`, { credentials: 'include' });
    if (!res.ok) return [];
    return (await res.json()).releases || [];
  } catch {
    // Список релизов - удобство: без него настройки всё равно сохраняются
    return [];
  }
}

async function save() {
  saving.value = true;
  try {
    // Пустой выбор означает "не трогать сборку": иначе сохранение любой другой
    // настройки снесло бы флоту Xray
    const xray = xrayReleases.value.find((r) => r.tag === selectedXray.value);
    const vktp = vktpReleases.value.find((r) => r.tag === selectedVktp.value);
    const body = {
      ...fleet,
      xray_version: xray ? xray.tag : '',
      xray_url: xray ? xray.asset_url : '',
      vktp_version: vktp ? vktp.tag : '',
      vktp_url: vktp ? vktp.asset_url : '',
      vk_links: vkLinksText.value
        .split('\n')
        .map((line) => line.trim())
        .filter(Boolean),
    };
    const res = await fetch('/api/admin/fleet', {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    if (!res.ok) throw new Error(await errorText(res));
    Object.assign(fleet, await res.json());
    loadError.value = '';
    notice.value = `Применено. Ноды подхватят конфиг ${fleet.config_version} на ближайшем подключении.`;
  } catch (err) {
    loadError.value = String(err.message || err);
  } finally {
    saving.value = false;
  }
}

async function restart(component) {
  restarting.value = true;
  try {
    const res = await fetch('/api/admin/fleet/restart', {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ component }),
    });
    if (!res.ok) throw new Error(await errorText(res));
    notice.value = `Команда ушла на ${(await res.json()).nodes} нод.`;
    loadError.value = '';
  } catch (err) {
    loadError.value = String(err.message || err);
  } finally {
    restarting.value = false;
  }
}

async function errorText(res) {
  try {
    return (await res.json()).message || `HTTP ${res.status}`;
  } catch {
    return `HTTP ${res.status}`;
  }
}
</script>
