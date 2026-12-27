/*
 * Files for a reply: picked from the phone's photos or files, uploaded at
 * once, and named by the reply when it is sent.
 */
import { randomUUID } from "expo-crypto";
import * as DocumentPicker from "expo-document-picker";
import { File } from "expo-file-system";
import * as ImagePicker from "expo-image-picker";
import { Platform } from "react-native";

import { messageOf } from "@/lib/api/client";
import { uploadAttachment } from "@/lib/api/inbox";
import { showToast } from "@/lib/toast";
import { compose, composing } from "./composing";

interface Picked {
  uri: string;
  name: string;
  type: string;
}

async function readFile(uri: string): Promise<Blob | Uint8Array> {
  return Platform.OS === "web" ? (await fetch(uri)).blob() : new File(uri).bytes();
}

function drop(conversation: string, key: string) {
  compose(conversation, { files: composing(conversation).files.filter((file) => file.key !== key) });
}

async function upload(workspace: string, conversation: string, { uri, name, type }: Picked) {
  const key = randomUUID();
  compose(conversation, { files: [...composing(conversation).files, { key, name, attachment: null }] });
  try {
    const attachment = await uploadAttachment(workspace, await readFile(uri), name, type);
    compose(conversation, {
      files: composing(conversation).files.map((file) => (file.key === key ? { ...file, attachment } : file)),
    });
  } catch (error) {
    drop(conversation, key);
    showToast(messageOf(error));
  }
}

export const removeFile = drop;

export async function attachPhotos(workspace: string, conversation: string) {
  const picked = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images", "videos"],
    allowsMultipleSelection: true,
  });
  for (const asset of picked.assets ?? []) {
    const name = asset.fileName ?? asset.uri.split("/").pop() ?? "photo.jpg";
    void upload(workspace, conversation, { uri: asset.uri, name, type: asset.mimeType ?? "image/jpeg" });
  }
}

export async function attachFiles(workspace: string, conversation: string) {
  const picked = await DocumentPicker.getDocumentAsync({ multiple: true, copyToCacheDirectory: true });
  for (const asset of picked.assets ?? []) {
    void upload(workspace, conversation, { uri: asset.uri, name: asset.name, type: asset.mimeType ?? "" });
  }
}
