import { authProfileFactory, authUserFactory } from "./auth";
import { appConfigFactory } from "./config";
import {
  identityRequestFactory,
  formRequestFactory,
  apiErrorFactory,
  requestContextFactory,
} from "./http";

export {
  authProfileFactory,
  authUserFactory,
  appConfigFactory,
  identityRequestFactory,
  formRequestFactory,
  apiErrorFactory,
  requestContextFactory,
};
export {
  identityRequestURL,
  privateCacheEntry,
  apiErrorResponseInit,
} from "./http";

export function resetFixtureSequences() {
  for (const factory of [
    authProfileFactory,
    authUserFactory,
    appConfigFactory,
    identityRequestFactory,
    formRequestFactory,
    apiErrorFactory,
    requestContextFactory,
  ]) {
    factory.rewindSequence();
  }
}
