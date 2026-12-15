// The catalogue as the server answers it: the time block (no account) and Discord (connected).
// The detail's operations carry no id or name in the API's types; they match the summary's by position.

export const timeblock = {
  id: "timeblock",
  name: "Time block",
  description: "Runs on a schedule",
  enabled: true,
  connection: "none",
  actions: [{ id: "every", name: "Every", description: "Runs at a regular interval" }],
  reactions: [],
};

export const discord = {
  id: "discord",
  name: "Discord",
  description: "Messages in a Discord channel",
  enabled: true,
  connection: "active",
  account_name: "jmk",
  actions: [],
  reactions: [{ id: "send_message", name: "Send message", description: "Posts a message in the connected channel" }],
};

export const services = { services: [timeblock, discord] };

export const details = {
  timeblock: {
    ...timeblock,
    actions: [
      {
        detection: "clock",
        fields: [
          { name: "value", type: "integer", required: true },
          { name: "unit", type: "string", required: true, options: ["minutes", "hours", "days", "months", "years"] },
          { name: "time_zone", type: "string", required: false },
        ],
        publishes: [
          { key: "time", type: "string" },
          { key: "date", type: "string" },
          { key: "weekday", type: "string" },
        ],
      },
    ],
    reactions: [],
  },
  discord: {
    ...discord,
    actions: [],
    reactions: [
      {
        fields: [{ name: "text", type: "string", required: true }],
        publishes: [{ key: "message_id", type: "string" }],
      },
    ],
  },
};
