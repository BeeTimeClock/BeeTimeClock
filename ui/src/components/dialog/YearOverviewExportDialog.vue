<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import BeeTimeClock from 'src/service/BeeTimeClock';
import { showErrorMessage } from 'src/helper/message';

const props = defineProps<{
  teamId?: number;
  teamName?: string;
}>();

const show = defineModel<boolean>('show', { required: true });

const { t } = useI18n();

const currentYear = new Date().getFullYear();
const years = Array.from({ length: 7 }, (_, i) => currentYear + 1 - i);
const selectedYear = ref(currentYear);
const isLoading = ref(false);

function fileNamePart(name: string) {
  const sanitized = name.trim().replace(/[/\\:*?"<>|\s\p{Cc}]/gu, '_');
  return sanitized === '' ? 'Team' : sanitized;
}

function download() {
  isLoading.value = true;
  const request =
    props.teamId != undefined
      ? BeeTimeClock.teamExportYearOverview(props.teamId, selectedYear.value)
      : BeeTimeClock.administrationExportYearOverview(selectedYear.value);

  request
    .then((result) => {
      if (result.status !== 200) return;

      const blob = new Blob([result.data], {
        type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      });
      const link = document.createElement('a');
      link.href = URL.createObjectURL(blob);
      link.download =
        props.teamId != undefined
          ? `Uebersicht_${fileNamePart(props.teamName ?? '')}_${selectedYear.value}.xlsx`
          : `Uebersicht_${selectedYear.value}.xlsx`;
      link.click();
      URL.revokeObjectURL(link.href);
      show.value = false;
    })
    .catch((error) => showErrorMessage(error))
    .finally(() => {
      isLoading.value = false;
    });
}
</script>

<template>
  <q-dialog v-model="show">
    <q-card style="min-width: 350px; max-width: 500px">
      <q-card-section>
        <div class="text-h6">{{ t('TITLE_EXPORT_YEAR_OVERVIEW') }}</div>
      </q-card-section>
      <q-card-section class="q-pt-none">
        <q-select
          v-model="selectedYear"
          :options="years"
          :label="t('LABEL_YEAR', 1)"
          outlined
          dense
        />
        <div class="text-caption text-grey-7 q-mt-md">
          {{ t('MSG_EXPORT_YEAR_OVERVIEW_HINT') }}
        </div>
      </q-card-section>
      <q-card-actions align="right">
        <q-btn flat :label="t('BTN_CANCEL')" v-close-popup />
        <q-btn
          color="primary"
          icon="download"
          :label="t('BTN_DOWNLOAD')"
          :loading="isLoading"
          @click="download"
        />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>
