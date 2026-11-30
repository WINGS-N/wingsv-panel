import { computed, ref, watch } from 'vue';

export function useListPage(items, fields, perPage = 25) {
  const query = ref('');
  const page = ref(1);
  const filtered = computed(() => {
    const terms = query.value.trim().toLocaleLowerCase().split(/\s+/).filter(Boolean);
    return items.value.filter((item) => {
      const text = fields(item)
        .filter((value) => value != null)
        .join(' ')
        .toLocaleLowerCase();
      return terms.every((term) => text.includes(term));
    });
  });
  const total = computed(() => filtered.value.length);
  const paged = computed(() => filtered.value.slice((page.value - 1) * perPage, page.value * perPage));
  watch(
    query,
    () => {
      page.value = 1;
    },
    { flush: 'sync' },
  );
  watch(
    total,
    () => {
      page.value = Math.min(page.value, Math.max(1, Math.ceil(total.value / perPage)));
    },
    { flush: 'sync' },
  );
  return { query, page, total, paged, perPage };
}
