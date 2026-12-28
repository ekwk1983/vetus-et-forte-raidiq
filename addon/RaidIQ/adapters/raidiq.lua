-- Native RaidIQ export: the canonical snapshot itself.

local _, ns = ...

ns.Adapters = ns.Adapters or {}
ns.Adapters.raidiq = {
    label = "RaidIQ",
    note = "Native RaidIQ character JSON. Paste it into RaidIQ.",
    Export = function(snapshot)
        return ns.Json.Encode(snapshot)
    end,
}
