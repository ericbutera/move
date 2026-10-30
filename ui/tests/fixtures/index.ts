import { stravaStatusFactory } from "./strava";
import { importSelectionFactory, previousUploadFactory } from "./uploads";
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
  stravaStatusFactory,
  activityPageFactory,
  duplicateFactory,
  importSelectionFactory,
  previousUploadFactory,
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
    stravaStatusFactory,
    activityPageFactory,
    duplicateFactory,
    importSelectionFactory,
    previousUploadFactory,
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
