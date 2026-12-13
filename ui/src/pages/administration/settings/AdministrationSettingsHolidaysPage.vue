<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { useQuasar, type QTableColumn } from 'quasar';
import BeeTimeClock from 'src/service/BeeTimeClock';
import { onMounted, ref } from 'vue';
import { HolidayCustom } from 'src/models/Holiday';
import type { ErrorResponse } from 'src/models/Base';
import { showErrorMessage, showInfoMessage } from 'src/helper/message';
import { formatTimestamp } from 'src/helper/formatter';
import { emptyPagination } from 'src/helper/objects';
import HolidayCustomCreateDialog from 'components/dialog/HolidayCustomCreateDialog.vue';

const { t } = useI18n();
const q = useQuasar();
const holidaysCustom = ref<HolidayCustom[]>([]);
const showCreateDialog = ref(false);

function formatHolidayDate(holiday: HolidayCustom): string {
  if (holiday.Day && holiday.Month) {
    return `${String(holiday.Day).padStart(2, '0')}.${String(holiday.Month).padStart(2, '0')}.`;
  }
  return formatTimestamp(holiday.Date, 'DD.MM.YYYY');
}

function formatDayFactor(dayFactor: number): string {
  return dayFactor > 0 && dayFactor < 1 ? t('LABEL_HALF_DAY') : t('LABEL_FULL_DAY');
}

const columns: QTableColumn<HolidayCustom>[] = [
  {
    name: 'name',
    field: 'Name',
    label: t('LABEL_NAME'),
    align: 'left',
  },
  {
    name: 'date',
    field: (row) => formatHolidayDate(row),
    label: t('LABEL_DATE'),
    align: 'left',
  },
  {
    name: 'yearly',
    field: (row) => (row.Day && row.Month ? '✓' : '-'),
    label: t('LABEL_YEARLY'),
    align: 'left',
  },
  {
    name: 'dayFactor',
    field: 'DayFactor',
    label: t('LABEL_DAY_FACTOR'),
    align: 'left',
    format: (val: number) => formatDayFactor(val),
  },
  {
    name: 'actions',
    field: () => '',
    label: t('LABEL_ACTION', 2),
    align: 'right',
  },
];

function loadHolidaysCustom() {
  BeeTimeClock.administrationHolidaysCustom()
    .then((result) => {
      if (result.status === 200) {
        holidaysCustom.value = result.data.Data.map((s) => HolidayCustom.fromApi(s));
      }
    })
    .catch((error: ErrorResponse) => {
      showErrorMessage(error.message);
    });
}

function onCreated() {
  loadHolidaysCustom();
  BeeTimeClock.administrationAbsenceRecalculate()
    .then(() => {
      showInfoMessage(t('MSG_HOLIDAY_CUSTOM_RECALCULATED', { item: t('LABEL_HOLIDAY') }));
    })
    .catch((error: ErrorResponse) => {
      showErrorMessage(error.message);
    });
}

function deleteHoliday(holiday: HolidayCustom) {
  q.dialog({
    title: t('LABEL_DELETE'),
    message: `${t('MSG_DELETE', { item: t('LABEL_HOLIDAY'), identifier: holiday.Name })} ${t('MSG_HOLIDAY_CUSTOM_DELETE_HINT')}`,
    cancel: true,
    persistent: true,
  }).onOk(() => {
    BeeTimeClock.administrationDeleteHolidayCustom(holiday.ID)
      .then(() => {
        showInfoMessage(t('MSG_DELETE_SUCCESS', { item: t('LABEL_HOLIDAY'), identifier: holiday.Name }));
        loadHolidaysCustom();
      })
      .catch((error: ErrorResponse) => {
        showErrorMessage(error.message);
      });
  });
}

onMounted(() => {
  loadHolidaysCustom();
});
</script>

<template>
  <q-page padding>
    <q-card>
      <q-card-section class="bg-primary text-white text-subtitle2">
        {{ t('LABEL_HOLIDAY', 2) }}
      </q-card-section>
      <q-card-section>
        <q-btn
          :label="t('LABEL_CREATE', { item: t('LABEL_HOLIDAY') })"
          class="full-width"
          color="positive"
          icon="add"
          @click="showCreateDialog = true"
        />
        <div class="text-caption text-grey q-mt-sm">
          {{ t('LABEL_HOLIDAY_CUSTOM_HINT') }}
        </div>
        <q-table
          class="q-mt-md"
          :rows="holidaysCustom"
          :columns="columns"
          row-key="ID"
          hide-pagination
          :pagination="emptyPagination"
        >
          <template v-slot:body-cell-actions="props">
            <q-td :props="props">
              <q-btn
                icon="delete"
                color="negative"
                dense
                flat
                @click="deleteHoliday(props.row)"
              />
            </q-td>
          </template>
        </q-table>
      </q-card-section>
    </q-card>
    <HolidayCustomCreateDialog v-model:show="showCreateDialog" @created="onCreated" />
  </q-page>
</template>

<style scoped></style>
