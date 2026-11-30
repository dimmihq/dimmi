/*
 * Server sizes for a self-hosted install, priced at the cheapest common
 * provider for each size (checked November 2026). The stack is two Go
 * processes, Postgres, Valkey, SeaweedFS and Caddy, which idle in a few
 * hundred MB; malware scanning needs about 1.5 GB more memory.
 */
export const SERVERS = [
  {
    name: "Minimum",
    price: "$6",
    where: "DigitalOcean or Vultr, with 1 GB of swap",
    specs: [
      ["CPU", "1 vCPU"],
      ["Memory", "1 GB"],
      ["Disk", "25 GB"],
    ],
    fits: "Trying dimmi out and small teams. Leaves malware scanning off.",
  },
  {
    name: "Recommended",
    price: "$7",
    where: "Hetzner CX23, or $24 at DigitalOcean",
    specs: [
      ["CPU", "2 vCPU"],
      ["Memory", "4 GB"],
      ["Disk", "40 GB"],
    ],
    fits: "Most teams, with malware scanning on and room for attachments and search.",
  },
  {
    name: "Large",
    price: "$10",
    where: "Hetzner CX33, or $48 at DigitalOcean",
    specs: [
      ["CPU", "4 vCPU"],
      ["Memory", "8 GB"],
      ["Disk", "80 GB"],
    ],
    fits: "Busy teams with many channels, large help centers and heavy AI traffic.",
  },
] as const;
