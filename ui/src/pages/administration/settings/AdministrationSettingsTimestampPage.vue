<script setup lang="ts">
import type { OfficeIPAddress, Settings } from 'src/models/Settings';
import { onMounted, ref } from 'vue';
import BeeTimeClock from 'src/service/BeeTimeClock';
import { useI18n } from 'vue-i18n';
import type { ErrorResponse } from 'src/models/Base';
import { showErrorMessage } from 'src/helper/message';

const { t } = useI18n();

const applicationSettings = ref<Settings | undefined>(undefined);
const newIpAddress = ref<OfficeIPAddress | null>();
const promptOfficeIpAdd = ref(false);

function loadSettings() {
  BeeTimeClock.administrationSettings().then((result) => {
    if (result.status === 200) {
      applicationSettings.value = result.data.Data;
    }
  }).catch((error: ErrorResponse) => {
    showErrorMessage(error.message);
  });
}

function updateSettings() {
  if (!applicationSettings.value) return;

  BeeTimeClock.administrationSettingsSave(applicationSettings.value).then(
    (result) => {
      if (result.status === 200) {
        applicationSettings.value = result.data.Data;
      }
    }
  ).catch((error: ErrorResponse) => {
    showErrorMessage(error.message);
  });
}

function addNewIpAddress() {
  if (!newIpAddress.value) return;
  if (!applicationSettings.value) return;

  applicationSettings.value.OfficeIPAddresses.push(newIpAddress.value);
}

onMounted(() => {
  loadSettings();
});
</script>

<template>
  <q-page padding>
    <div v-if="applicationSettings">
      <q-card>
        <q-card-section class="bg-primary text-white text-subtitle2">
          {{ t('MENU_TIMESTAMP') }}
        </q-card-section>
        <q-list separator>
          <q-item tag="label" v-ripple>
            <q-item-section>
              <q-item-label>
                {{ t('LABEL_CHECKIN_DETECTION_BY_IP_ADDRESS') }}
              </q-item-label>
            </q-item-section>
            <q-item-section side top>
              <q-toggle
                v-model="applicationSettings.CheckinDetectionByIPAddress"
              />
            </q-item-section>
          </q-item>
          <q-item tag="label" v-ripple>
            <q-item-section>
              <q-item-label>
                {{ t('LABEL_TIMESTAMP_NEEDS_APPROVAL_FOR_CORRECTION') }}
              </q-item-label>
              <q-item-label caption>
                {{ t('LABEL_TIMESTAMP_NEEDS_APPROVAL_FOR_CORRECTION_HINT') }}
              </q-item-label>
            </q-item-section>
            <q-item-section side top>
              <q-toggle
                v-model="applicationSettings.TimestampNeedsApprovalForCorrection"
              />
            </q-item-section>
          </q-item>
        </q-list>
      </q-card>
      <q-card class="q-mt-lg">
        <q-card-section class="bg-primary text-white text-subtitle2">
          Office IPs
        </q-card-section>
        <q-card-section>
          <q-list>
            <q-item
              v-for="officeIp in applicationSettings.OfficeIPAddresses"
              :key="officeIp.ID"
            >
              <q-item-section>
                <q-item-label>{{ officeIp.IPAddress }}</q-item-label>
                <q-item-label caption>{{ officeIp.Description }}</q-item-label>
              </q-item-section>
            </q-item>
            <q-item>
              <q-btn
                class="full-width"
                :label="t('BTN_ADD')"
                color="primary"
                @click="
                  newIpAddress = {} as OfficeIPAddress;
                  promptOfficeIpAdd = true;
                "
              />
            </q-item>
          </q-list>
        </q-card-section>
      </q-card>
      <q-btn
        class="full-width q-mt-lg"
        color="primary"
        :label="t('BTN_SAVE')"
        @click="updateSettings"
      />
    </div>
    <q-dialog v-model="promptOfficeIpAdd">
      <q-card v-if="newIpAddress">
        <q-card-section>
          <q-input
            :label="t('LABEL_IP_ADDRESS')"
            v-model="newIpAddress.IPAddress"
          />
          <q-input
            :label="t('LABEL_DESCRIPTION')"
            v-model="newIpAddress.Description"
          />
        </q-card-section>
        <q-card-actions>
          <q-btn
            :label="t('BTN_CANCEL')"
            v-close-popup
            type="reset"
            color="negative"
          />
          <q-btn
            :label="t('BTN_ADD')"
            v-close-popup
            @click="addNewIpAddress"
            color="positive"
          />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </q-page>
</template>

<style scoped></style>
