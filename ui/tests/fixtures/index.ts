import { uploadHistoryFactory } from "./uploadHistory";
import { stravaStatusFactory } from "./strava";
import { importCommandFactory } from "./uploads";
import {
  activityPageFactory,
  duplicateFactory,
  activityFactory,
  importResultFactory,
} from "./activities";
import { problemFactory } from "./problems";
import { authProfileFactory, authUserFactory } from "./auth";
import { appConfigFactory } from "./config";
import {
  identityRequestFactory,
  formRequestFactory,
  apiErrorFactory,
  requestContextFactory,
} from "./http";

export {
  uploadHistoryFactory,
  stravaStatusFactory,
  activityPageFactory,
  duplicateFactory,
  importCommandFactory,
  activityFactory,
  importResultFactory,
  authProfileFactory,
  authUserFactory,
  appConfigFactory,
  identityRequestFactory,
  formRequestFactory,
  apiErrorFactory,
  problemFactory,
  requestContextFactory,
};
export {
  identityRequestURL,
  privateCacheEntry,
  apiErrorResponseInit,
} from "./http";

export function resetFixtureSequences() {
  for (const factory of [
    uploadHistoryFactory,
    stravaStatusFactory,
    activityPageFactory,
    duplicateFactory,
    importCommandFactory,
    activityFactory,
    importResultFactory,
    authProfileFactory,
    authUserFactory,
    appConfigFactory,
    identityRequestFactory,
    formRequestFactory,
    apiErrorFactory,
    problemFactory,
    requestContextFactory,
  ]) {
    factory.rewindSequence();
  }
}
