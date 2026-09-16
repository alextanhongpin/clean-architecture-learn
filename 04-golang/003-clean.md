
- cmd: where core actions are stored in
- types: standard package types, not related to business
- domain: business rules and domain types stays here, doesn't have to mimic database table
- ports+adapters: external types, ports is the interface, adapters are the implementation
  - repository belongs here
- usecases: uses ports to coordinate workflows
- controller: a transport layer for rest API
