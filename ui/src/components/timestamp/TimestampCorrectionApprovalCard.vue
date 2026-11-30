<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { date, type QTableColumn, useQuasar } from 'quasar';
import BeeTimeClock from 'src/service/BeeTimeClock';
import { showErrorMessage, showInfoMessage } from 'src/helper/message';
import { formatTimeRange, formatTimestamp } from 'src/helper/formatter';
import { emptyPagination } from 'src/helper/objects';
import type { Team } from 'src/models/Team';
import type { User } from 'src/models/Authentication';
import {
  type TimestampCorrection,
  type TimestampCorrectionGrouped,
  type TimestampCorrectionSignRequest,
  timestampCorrectionDay,
  TimestampCorrectionSignedStatus,
} from 'src/models/Timestamp';

const { t } = useI18n();
const $q = useQuasar();

const props = defineProps<{ team: Team }>();
const emits = defineEmits(['signed']);

const openCorrections = ref<TimestampCorrectionGrouped>({});

interface OpenCorrectionRow {
  correction: TimestampCorrection;
  user: User | undefined;
}

const rows = computed<OpenCorrectionRow[]>(() =>
  Object.entries(openCorrections.value)
    .flatMap(([userId, corrections]: [string, TimestampCorrection[]]) =>
      corrections.map((correction) => ({
        correction,
        user: props.team.membersMapped.find(
          (member) => member.UserID === Number(userId),
        )?.userMapped,
      })),
    )
    .sort(
      (a, b) =>
        new Date(a.correction.CreatedAt).getTime() -
        new Date(b.correction.CreatedAt).getTime(),
    ),
);

const columns = [
  {
    name: 'user',
    label: t('LABEL_USER'),
    field: (row: OpenCorrectionRow) => row.user,
    align: 'left',
    format: (val: User | undefined) => val?.displayName ?? '-',
  },
  {
    name: 'day',
    label: t('LABEL_DAY'),
    field: (row: OpenCorrectionRow) => row.correction,
    align: 'left',
  },
  {
    name: 'old',
    label: t('LABEL_OLD_COMING') + ' / ' + t('LABEL_OLD_GOING'),
    field: (row: OpenCorrectionRow) => row.correction,
    align: 'left',
  },
  {
    name: 'new',
    label: t('LABEL_NEW_COMING') + ' / ' + t('LABEL_NEW_GOING'),
    field: (row: OpenCorrectionRow) => row.correction,
    align: 'left',
  },
  {
    name: 'changeReason',
    label: t('LABEL_REASON'),
    field: (row: OpenCorrectionRow) => row.correction.ChangeReason,
    align: 'left',
  },
  {
    name: 'actions',
    label: '',
    align: 'right',
  },
] as QTableColumn[];

function correctionDay(correction: TimestampCorrection) {
  return formatTimestamp(timestampCorrectionDay(correction), 'ddd DD.MM.YYYY');
}

function load() {
  BeeTimeClock.timestampCorrectionTeamOpen(props.team.ID)
    .then((result) => {
      if (result.status === 200) {
        openCorrections.value = result.data.Data ?? {};
      }
    })
    .catch((error) => showErrorMessage(error));
}

function signCorrection(
  correction: TimestampCorrection,
  status: TimestampCorrectionSignedStatus,
  message?: string,
) {
  BeeTimeClock.timestampCorrectionTeamSign(props.team.ID, correction.ID, {
    Status: status,
    Message: message,
  } as TimestampCorrectionSignRequest)
    .then((result) => {
      if (result.status === 200) {
        showInfoMessage(t('MSG_CREATE_SUCCESS'));
        load();
        emits('signed');
      }
    })
    .catch((error) => showErrorMessage(error));
}

function acceptCorrection(correction: TimestampCorrection) {
  $q.dialog({
    title: t('TITLE_ACCEPT'),
    message: t('MSG_ARE_YOU_SURE'),
    cancel: true,
    persistent: true,
  }).onOk(() =>
    signCorrection(correction, TimestampCorrectionSignedStatus.Accepted),
  );
}

function declineCorrection(correction: TimestampCorrection) {
  $q.dialog({
    title: t('TITLE_DECLINE'),
    message: t('MSG_TIMESTAMP_CORRECTION_DECLINE'),
    prompt: { model: '', type: 'text' },
    cancel: true,
    persistent: true,
  }).onOk((data) =>
    signCorrection(correction, TimestampCorrectionSignedStatus.Declined, data),
  );
}

watch(() => props.team, load, { immediate: true });

defineExpose({ load });
</script>

<template>
  <q-card v-if="rows.length > 0" flat bordered>
    <q-card-section class="row items-center q-pb-none">
      <q-icon name="pending_actions" color="warning" size="20px" class="q-mr-sm" />
      <span class="text-subtitle2">
        {{ t('LABEL_TIMESTAMP_CORRECTION_VIEW') }} — {{ t('LABEL_IN_REVIEW') }}
      </span>
      <q-badge color="warning" :label="rows.length" class="q-ml-sm" />
    </q-card-section>
    <q-table
      :columns="columns"
      :rows="rows"
      :pagination="emptyPagination"
      flat
      hide-pagination
    >
      <template v-slot:body="props">
        <q-tr :props="props">
          <q-td v-for="col in props.cols" :key="col.name" :props="props">
            <template v-if="col.name === 'day'">
              {{ correctionDay(props.row.correction) }}
            </template>
            <template v-else-if="col.name === 'old'">
              {{
                formatTimeRange(
                  props.row.correction.OldComingTimestamp,
                  props.row.correction.OldGoingTimestamp,
                )
              }}
            </template>
            <template v-else-if="col.name === 'new'">
              {{
                formatTimeRange(
                  props.row.correction.NewComingTimestamp,
                  props.row.correction.NewGoingTimestamp,
                )
              }}
              <q-icon
                v-if="props.row.correction.Homeoffice"
                name="home"
                color="primary"
                size="16px"
                class="q-ml-xs"
              >
                <q-tooltip>{{ t('LABEL_HOMEOFFICE') }}</q-tooltip>
              </q-icon>
            </template>
            <template v-else-if="col.name === 'changeReason'">
              <div class="correction-reason">
                {{ props.row.correction.ChangeReason }}
                <q-tooltip>{{ props.row.correction.ChangeReason }}</q-tooltip>
              </div>
              <div class="text-caption text-grey-7">
                {{
                  date.formatDate(
                    props.row.correction.CreatedAt,
                    'DD.MM.YYYY HH:mm',
                  )
                }}
              </div>
            </template>
            <template v-else-if="col.name === 'actions'">
              <q-btn
                flat
                round
                color="positive"
                icon="check_circle"
                @click="acceptCorrection(props.row.correction)"
              >
                <q-tooltip>{{ t('TITLE_ACCEPT') }}</q-tooltip>
              </q-btn>
              <q-btn
                flat
                round
                color="negative"
                icon="cancel"
                @click="declineCorrection(props.row.correction)"
              >
                <q-tooltip>{{ t('TITLE_DECLINE') }}</q-tooltip>
              </q-btn>
            </template>
            <template v-else>{{ col.value }}</template>
          </q-td>
        </q-tr>
      </template>
    </q-table>
  </q-card>
</template>

<style scoped>
.correction-reason {
  max-width: 320px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
