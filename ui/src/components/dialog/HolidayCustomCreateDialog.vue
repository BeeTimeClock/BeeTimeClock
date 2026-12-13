<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import BeeTimeClock from 'src/service/BeeTimeClock';
import type { ApiHolidayCustomCreateRequest } from 'src/models/Holiday';
import type { ErrorResponse } from 'src/models/Base';
import { showErrorMessage } from 'src/helper/message';

const show = defineModel('show', { type: Boolean, default: false });
const emits = defineEmits(['created']);
const { t } = useI18n();

const dayFactorOptions = [
  { value: 1, label: t('LABEL_FULL_DAY') },
  { value: 0.5, label: t('LABEL_HALF_DAY') },
];

const monthOptions = Array.from({ length: 12 }, (_, index) => ({
  value: index + 1,
  label: new Date(2000, index, 1).toLocaleString(undefined, { month: 'long' }),
}));

const formData = ref({
  Name: '',
  Yearly: true,
  Day: null as number | null,
  Month: null as number | null,
  Date: '',
  DayFactor: 1,
});

function initForm() {
  formData.value = {
    Name: '',
    Yearly: true,
    Day: null,
    Month: null,
    Date: '',
    DayFactor: 1,
  };
}

function daysInMonth(month: number | null): number {
  return new Date(2024, month ?? 1, 0).getDate();
}

function submitForm() {
  const request: ApiHolidayCustomCreateRequest = {
    Name: formData.value.Name,
    Yearly: formData.value.Yearly,
    DayFactor: formData.value.DayFactor,
  };

  if (formData.value.Yearly && formData.value.Day && formData.value.Month) {
    request.Day = formData.value.Day;
    request.Month = formData.value.Month;
  } else {
    request.Date = `${formData.value.Date}T00:00:00Z`;
  }

  BeeTimeClock.administrationCreateHolidayCustom(request)
    .then((result) => {
      if (result.status === 200) {
        show.value = false;
        emits('created', result.data.Data);
      }
    })
    .catch((error: ErrorResponse) => {
      showErrorMessage(error.message);
    });
}
</script>

<template>
  <q-dialog v-model="show" @before-show="initForm">
    <q-card style="min-width: 400px">
      <q-card-section class="bg-primary text-white text-h6">
        {{ t('LABEL_CREATE', { item: t('LABEL_HOLIDAY') }) }}
      </q-card-section>
      <q-form @submit="submitForm">
        <q-card-section>
          <q-input
            v-model="formData.Name"
            :label="t('LABEL_NAME')"
            :rules="[(val) => !!val || t('LABEL_FIELD_REQUIRED')]"
          />
          <q-toggle v-model="formData.Yearly" :label="t('LABEL_YEARLY')" />
          <div v-if="formData.Yearly" class="row q-col-gutter-sm">
            <div class="col-4">
              <q-input
                v-model.number="formData.Day"
                type="number"
                :label="t('LABEL_DAY')"
                :min="1"
                :max="daysInMonth(formData.Month)"
                :rules="[
                  (val) => !!val || t('LABEL_FIELD_REQUIRED'),
                  (val) => (val >= 1 && val <= daysInMonth(formData.Month)) || t('LABEL_FIELD_REQUIRED'),
                ]"
              />
            </div>
            <div class="col-8">
              <q-select
                v-model="formData.Month"
                :options="monthOptions"
                :label="t('LABEL_MONTH')"
                emit-value
                map-options
                :rules="[(val) => !!val || t('LABEL_FIELD_REQUIRED')]"
              />
            </div>
          </div>
          <q-input
            v-else
            v-model="formData.Date"
            type="date"
            :label="t('LABEL_DATE')"
            stack-label
            :rules="[(val) => !!val || t('LABEL_FIELD_REQUIRED')]"
          />
          <q-option-group
            v-model="formData.DayFactor"
            :options="dayFactorOptions"
            inline
            class="q-mt-sm"
          />
          <div class="text-caption text-grey q-mt-sm">
            {{ t('LABEL_HOLIDAY_CUSTOM_HINT') }}
          </div>
        </q-card-section>
        <q-card-actions align="right">
          <q-btn color="negative" v-close-popup :label="t('LABEL_CANCEL')" />
          <q-btn color="positive" type="submit" :label="t('LABEL_SAVE')" />
        </q-card-actions>
      </q-form>
    </q-card>
  </q-dialog>
</template>

<style scoped></style>
