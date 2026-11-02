import { test } from "node:test";
import assert from "node:assert/strict";
import {
  archiveFingerprint,
  transferID,
  archiveUploadOptions,
} from "./archiveUpload.ts";

const endpoint = "https://move.example/api/uploads/archives/tus/";

test("resumption is scoped to owner, provider, endpoint and file identity", () => {
  const file = new File(["archive"], "history.zip", { lastModified: 123 });
  const options = { endpoint, owner: "first", provider: "garmin" };
  const fingerprint = archiveFingerprint(file, options);
  assert.equal(fingerprint, archiveFingerprint(file, { ...options }));
  for (const changed of [
    { owner: "second" },
    { provider: "strava" },
    { endpoint: endpoint + "other/" },
  ]) {
    assert.notEqual(
      fingerprint,
      archiveFingerprint(file, { ...options, ...changed }),
    );
  }
  assert.notEqual(
    fingerprint,
    archiveFingerprint(
      new File(["archive"], "history.zip", { lastModified: 124 }),
      options,
    ),
  );
});

test("upload IDs only come from the expected API endpoint", () => {
  const id =
    "c26756d4-47ce-440e-bc74-9811f3059ff8_0ae227c7-1d36-4642-9922-fd5844576fc7";
  assert.equal(transferID(endpoint + id, endpoint), id);
  assert.equal(transferID("/api/uploads/archives/tus/" + id, endpoint), id);
  for (const location of [
    endpoint + "../other",
    "https://other.example/" + id,
    endpoint + id + "/file",
  ]) {
    assert.throws(() => transferID(location, endpoint));
  }
});

test("new archive transfers send the server-required filename and provider", async () => {
  const file = new File(["archive"], "history.zip", { lastModified: 123 });
  for (const provider of ["garmin", "strava"]) {
    const options = { endpoint, owner: "owner", provider };
    const upload = archiveUploadOptions(file, options);
    assert.deepEqual(upload.metadata, { filename: "history.zip", provider });
    assert.equal(await upload.fingerprint(), archiveFingerprint(file, options));
    assert.equal(upload.removeFingerprintOnSuccess, false);
  }
});
