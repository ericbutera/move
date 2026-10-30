import { Factory } from "fishery";
import type { Upload } from "tus-js-client";
import type { ImportSelection } from "@/lib/uploads/importApi";
import { appConfigFactory } from "./config";

export const sourceID = "00000000-0000-4000-8000-000000000002";
export const uploadEndpoint = () =>
  `${appConfigFactory.build().API_URL}/uploads/`;
export const uploadURL = () => `${uploadEndpoint()}${sourceID}`;

export const importSelectionFactory = Factory.define<ImportSelection>(() => ({
  id: sourceID,
  allowDuplicates: false,
}));

type PreviousUpload = Awaited<
  ReturnType<Upload["findPreviousUploads"]>
>[number];
export const previousUploadFactory = Factory.define<PreviousUpload>(() => ({
  size: 18,
  metadata: {},
  creationTime: "2026-10-30",
  urlStorageKey: "saved",
  uploadUrl: uploadURL(),
  parallelUploadUrls: null,
}));
