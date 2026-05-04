* The configuration should be modelled as an appliance, the user should not have to look at the machinery, but only user relevant configuration
  * top level kcl schema
    * models the relevant tuneable configuration surface of each agent
  * generates
    * AMQP server CRD
    * topology server CRDS Declaring the exchange, queue, dlq, and corresponding bindings
    * relevant workloads for the agents
  *
