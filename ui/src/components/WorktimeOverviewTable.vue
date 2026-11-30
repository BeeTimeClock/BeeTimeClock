<script setup lang="ts">
import { formatIndustryHourMinutes, formatTimestamp } from 'src/helper/formatter';
import { ref } from 'vue';
import type {
  Timestamp,
  TimestampCorrection,
  TimestampGroup,
} from 'src/models/Timestamp';
import { TimestampCorrectionSignedStatus } from 'src/models/Timestamp';
import formatDate = date.formatDate;
import { date, type QTableColumn, useQuasar } from 'quasar';
import { useI18n } from 'vue-i18n';
import TimestampCorrectionDialog from 'components/TimestampCorrectionDialog.vue';
import { User } from 'src/models/Authentication';

const { t } = useI18n();
const q = useQuasar();

const value = defineModel<TimestampGroup[]>({ required: true });
const allowDelete = defineModel('allow-delete', {
  type: Boolean,
  default: false,
});

const disableEdit = defineModel('disable-edit', {
  type: Boolean,
  default: false,
});

const emits = defineEmits(['create', 'delete']);

const columns = [
  {
    name: 'Date',
    required: true,
    label: t('LABEL_DATE'),
    align: 'left',
    field: 'Date',
    format: (val: Date) => `${formatDate(val, 'ddd. DD.MM.YYYY')}`,
    sortable: true,
  },
  {
    name: 'WorkingHours',
    align: 'left',
    label: t('LABEL_WORKING_HOURS'),
    field: 'WorkingHours',
    format: (val: number) => formatIndustryHourMinutes(val),
  },
  {
    name: 'SubtractedHours',
    align: 'left',
    label: t('LABEL_SUBTRACTED_HOURS'),
    field: 'SubtractedHours',
    format: (val: number) => formatIndustryHourMinutes(val),
  },
  {
    name: 'OvertimeHours',
    align: 'left',
    label: t('LABEL_OVERTIME_HOURS'),
    field: 'OvertimeHours',
    format: (val: number) => formatIndustryHourMinutes(val),
  },
  {
    name: 'IsHomeoffice',
    align: 'left',
    label: t('LABEL_HOMEOFFICE'),
    field: 'IsHomeoffice',
  },
] as QTableColumn[];

const pagination = {
  page: 1,
  rowsPerPage: 0,
};

function formatDateTemplate(date: Date, format: string): string {
  return formatDate(date, format);
}

const selectedTimestamp = ref<Timestamp | null>(null);
const isTimestampCorrentViewVisible = ref(false);
const promptNewTimestampCorrection = ref(false);

function promptTimestampCorrectionView(timestamp: Timestamp) {
  selectedTimestamp.value = timestamp;
  isTimestampCorrentViewVisible.value = true;
}

function correctionStatusLabel(correction: TimestampCorrection) {
  if (correction.SignedStatus === TimestampCorrectionSignedStatus.Accepted)
    return t('LABEL_ACCEPTED');
  if (correction.SignedStatus === TimestampCorrectionSignedStatus.Declined)
    return t('LABEL_ABGELEHNT');
  return t('LABEL_PENDING');
}

function correctionStatusColor(correction: TimestampCorrection) {
  if (correction.SignedStatus === TimestampCorrectionSignedStatus.Accepted)
    return 'positive';
  if (correction.SignedStatus === TimestampCorrectionSignedStatus.Declined)
    return 'negative';
  return 'warning';
}

function deleteTimestamp(timestamp: Timestamp) {
  q.dialog({
    title: t('LABEL_DELETE'),
    message: t('LABEL_DELETE_TIMESTAMP_CONFIRM'),
    cancel: true,
    persistent: true,
  }).onOk(() => {
    emits('delete', timestamp);
  });
}
</script>

<template>
  <q-table
    flat
    bordered
    :rows="value"
    :columns="columns"
    row-key="Date"
    :pagination="pagination"
    hide-pagination
  >
    <template v-slot:header="props">
      <q-tr :props="props">
        <q-th auto-width />
        <q-th v-for="col in props.cols" :key="col.name" :props="props">
          {{ col.label }}
        </q-th>
      </q-tr>
    </template>
    <template v-slot:body="props">
      <q-tr :props="props">
        <q-td auto-width>
          <q-btn
            size="sm"
            color="accent"
            round
            dense
            @click="props.expand = !props.expand"
            :icon="props.expand ? 'remove' : 'add'"
          />
        </q-td>
        <q-td v-for="col in props.cols" :key="col.name" :props="props">
          <div v-if="col.name == 'IsHomeoffice'">
            <q-icon
              size="large"
              :name="props.row.IsHomeoffice ? 'check_circle' : 'cancel'"
              :color="props.row.IsHomeoffice ? 'positive' : ''"
            />
          </div>
          <div v-else>
            {{ col.value }}
          </div>
        </q-td>
      </q-tr>
      <q-tr v-show="props.expand" :props="props">
        <q-td colspan="100%">
          <q-markup-table>
            <thead>
              <q-tr>
                <q-th class="text-left">{{ t('LABEL_COMING_TIMESTAMP') }}</q-th>
                <q-th class="text-left">{{ t('LABEL_GOING_TIMESTAMP') }}</q-th>
                <q-th></q-th>
              </q-tr>
            </thead>
            <tbody>
              <tr v-for="timestamp in props.row.Timestamps" :key="timestamp.ID">
                <td>
                  {{ formatDateTemplate(timestamp.ComingTimestamp, 'HH:mm') }}
                  <q-icon
                    size="large"
                    :name="timestamp.IsHomeoffice ? 'check_circle' : 'cancel'"
                    :color="timestamp.IsHomeoffice ? 'positive' : ''"
                  >
                    <q-tooltip>Homeoffice</q-tooltip>
                  </q-icon>
                </td>
                <td>
                  <div
                    v-if="
                      timestamp.GoingTimestamp &&
                      new Date(timestamp.GoingTimestamp).getFullYear() != 1
                    "
                  >
                    {{ formatDateTemplate(timestamp.GoingTimestamp, 'HH:mm') }}
                    <q-icon
                      size="large"
                      :name="
                        timestamp.IsHomeofficeGoing ? 'check_circle' : 'cancel'
                      "
                      :color="timestamp.IsHomeofficeGoing ? 'positive' : ''"
                    >
                      <q-tooltip>Homeoffice</q-tooltip>
                    </q-icon>
                  </div>
                </td>
                <td>
                  <q-btn
                    color="primary"
                    class="q-mr-md"
                    :disable="timestamp.Corrections.length == 0"
                    icon="pending_actions"
                    @click="promptTimestampCorrectionView(timestamp)"
                  />
                  <q-btn
                    v-if="!disableEdit"
                    color="primary"
                    icon="edit"
                    @click="
                      selectedTimestamp = timestamp;
                      promptNewTimestampCorrection = true;
                    "
                  />
                  <q-btn
                    v-if="allowDelete"
                    class="q-ml-md"
                    color="negative"
                    icon="delete"
                    @click="deleteTimestamp(timestamp)"
                  />
                </td>
              </tr>
            </tbody>
          </q-markup-table>
        </q-td>
      </q-tr>
    </template>
  </q-table>
  <TimestampCorrectionDialog
    v-if="selectedTimestamp"
    v-model:show="promptNewTimestampCorrection"
    v-model="selectedTimestamp"
    @refresh="emits('create')"
  />
  <q-dialog v-model="isTimestampCorrentViewVisible" persistent>
    <q-card class="q-dialog-plugin full-width">
      <q-card-section>
        <div class="text-h6">{{ t('LABEL_TIMESTAMP_CORRECTION_VIEW') }}</div>
      </q-card-section>
      <q-card-section>
        <q-markup-table flat>
          <thead>
            <tr>
              <th>{{ t('LABEL_REASON') }}</th>
              <th>{{ t('LABEL_OLD_COMING') }}</th>
              <th>{{ t('LABEL_OLD_GOING') }}</th>
              <th>{{ t('LABEL_NEW_COMING') }}</th>
              <th>{{ t('LABEL_NEW_GOING') }}</th>
              <th>{{ t('LABEL_CREATED_AT') }}</th>
              <th>{{ t('LABEL_STATUS') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="correction in selectedTimestamp?.Corrections"
              :key="correction.ID"
            >
              <td>{{ correction.ChangeReason }}</td>
              <td>{{ formatTimestamp(correction.OldComingTimestamp) }}</td>
              <td>{{ formatTimestamp(correction.OldGoingTimestamp) }}</td>
              <td>{{ formatTimestamp(correction.NewComingTimestamp) }}</td>
              <td>{{ formatTimestamp(correction.NewGoingTimestamp) }}</td>
              <td>
                {{ date.formatDate(correction.CreatedAt, 'DD.MM.YYYY HH:mm') }}
              </td>
              <td>
                <q-chip
                  dense
                  size="sm"
                  :color="correctionStatusColor(correction)"
                  text-color="white"
                  :label="correctionStatusLabel(correction)"
                />
                <div
                  v-if="correction.SignedUser"
                  class="text-caption text-grey-7"
                >
                  {{ t('LABEL_SIGNED_BY') }}
                  {{ User.fromApi(correction.SignedUser).displayName }}
                </div>
                <div v-if="correction.SignedMessage" class="text-caption">
                  {{ correction.SignedMessage }}
                </div>
              </td>
            </tr>
          </tbody>
        </q-markup-table>
      </q-card-section>
      <q-card-actions>
        <q-btn v-close-popup :label="t('BTN_CLOSE')" color="primary" />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<style scoped></style>
