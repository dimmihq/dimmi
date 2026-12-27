import { activityOf } from "./activity";

describe("activityOf", () => {
  it.each([
    ["POST", "/conversations/conv_1/replies", "reply_sent"],
    ["POST", "/workspaces", "workspace_created"],
    ["POST", "/broadcasts/bc_1/send", "broadcast_sent"],
    ["POST", "/articles/art_1/publications", "article_published"],
    ["POST", "/articles/art_1/translations/fr/publications?notify=1", "article_published"],
    ["PATCH", "/widget-settings/wgt_1", "messenger_changed"],
  ])("names %s %s", (method, path, name) => {
    expect(activityOf(method, path)).toBe(name);
  });

  it.each([
    ["GET", "/conversations/conv_1/replies"],
    ["POST", "/conversations/conv_1/replies/drafts"],
    ["DELETE", "/workspaces"],
    ["POST", "/broadcasts/bc_1/pause"],
  ])("says nothing about %s %s", (method, path) => {
    expect(activityOf(method, path)).toBeUndefined();
  });
});
