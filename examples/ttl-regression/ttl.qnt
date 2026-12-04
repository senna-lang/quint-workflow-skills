module ttl {
  const allowHitAtExpiry: bool
  pure val ttlTicks = 2

  type Lookup = Unread | Hit | Miss
  type State = { now: int, stored: bool, lookup: Lookup }
  var state: State

  action init = state' = { now: 0, stored: false, lookup: Unread }

  action storeEntry = all {
    not(state.stored),
    state' = { ...state, stored: true },
  }

  action advanceToExpiry = all {
    state.stored,
    state.now == 0,
    state' = { ...state, now: ttlTicks },
  }

  action readAtExpiry = all {
    state.stored,
    state.now == ttlTicks,
    state.lookup == Unread,
    state' = { ...state, lookup: if (allowHitAtExpiry) Hit else Miss },
  }

  action step = any { storeEntry, advanceToExpiry, readAtExpiry }

  val noExpiredHit = state.lookup != Hit or state.now < ttlTicks
  val expiryMiss = state.now == ttlTicks and state.lookup == Miss
}

module ttlBeforeFix {
  import ttl(allowHitAtExpiry = true).*
}

module ttlAfterFix {
  import ttl(allowHitAtExpiry = false).*
}
