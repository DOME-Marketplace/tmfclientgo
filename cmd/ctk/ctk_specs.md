
## TMF620 `productOffering` Conformance Test Specification

### Global Rules & Definitions

* **Data Context**: A state object (`Context`) must be maintained across steps to store identifiers and state variables (e.g., `Context.targetId`).
* **Object Creation**: All objects have to be created locally with the `NewTMFObjectFromMap()` method of the library, and sent to the server through the `TMFCreate()` method.
* **Modification Operation**: After local modification, the object should be sent to the server with the `TMFPatch()` method.
* **Retrieval Operations**: Must be done both with the `TMFGetOne()` and `TMFGetAll()` methods of the library, when applicable.

### Step 1: Resource Creation

**Goal**: Verify that the server creates a `productOffering` entity according to mandatory rules.

1. **Operation**: Create a TMF Object using the `TMFCreate()` method.
2. **Payload Data**:
* `name` = `"Fiber BroadBand 100Mbps"` (String)
* `lifecycleStatus` = `"In Design"` (String)
* `lastUpdate` = Current ISO-8601 Timestamp (e.g., `"2026-07-28T08:00:00Z"`)
* `@type` = `"productOffering"` (String)


3. **Verifications**:
* **HTTP Status Code**: Must equal `201 Created`.
* **Mandatory Response Fields**:
* Response payload must contain `id` (non-empty string).
* Response payload must contain `href` (non-empty string).
* Response `name` must equal `"Fiber BroadBand 100Mbps"`.
* Response `lifecycleStatus` must equal `"In Design"`.
* Response `@type` must equal `"productOffering"`.




4. **State Persistence**: Save the returned `id` field from the response payload into `Context.targetId`.

---

### Step 2: Individual Entity Retrieval

**Goal**: Verify that an existing resource can be retrieved by its unique identifier.

1. **Operation**: Retrieve a TMF Object with the `TMFGetOne()` method.
2. **Payload Data**: The id used in the retrieval operation is the one returned in Step 1, `Context.targetId`.
3. **Verifications**:
* **HTTP Status Code**: Must equal `200 OK`.
* **Data Integrity**:
* Returned `id` must equal `Context.targetId`.
* Returned `name` must equal `"Fiber BroadBand 100Mbps"`.
* Returned `lifecycleStatus` must equal `"In Design"`.
* Returned `@type` must equal `"productOffering"`.
* Returned `lastUpdate` must be present.





---

### Step 3: Collection Retrieval & Filtering

**Goal**: Verify that the created item appears in the resource list.

1. **Operation**: Retrieve TMF Objects using `TMFGetList()` method.
2. **Payload Data**: None.
3. **Verifications**:
* **HTTP Status Code**: Must equal `200 OK`.
* **Data Integrity**:
* Response body must be an array of objects.
* Search the array for an entry where `entry.id == Context.targetId`. Assert that at least one match is found.





---

### Step 4: Resource Modification (JSON Merge Patch)

**Goal**: Verify partial update capabilities and immutable field enforcement.

1. **Operation**: Update the TMF Object with the `TMFPatch()` method.
2. **Payload Data**: Modify the current object with the following field values:
* `name` = `"Fiber BroadBand 200Mbps"` (String)
* `lifecycleStatus` = `"Active"` (String)


3. **Verifications**:
* **HTTP Status Code**: Must equal `200 OK`.
* **Data Integrity**:
* Response `id` must remain unchanged (`Context.targetId`).
* Response `name` must equal `"Fiber BroadBand 200Mbps"`.
* Response `lifecycleStatus` must equal `"Active"`.





---

### Step 5: Verification of Updated State

**Goal**: Ensure the modifications made in Step 4 persisted correctly in the database/backend.

1. **Operation**: Retrieve a TMF Object with the `TMFGetOne()` method.
2. **Payload Data**: The id used in the retrieval operation is the one returned in Step 1, `Context.targetId`.
3. **Verifications**:
* **HTTP Status Code**: Must equal `200 OK`.
* **Data Integrity**:
* Returned `name` must equal `"Fiber BroadBand 200Mbps"`.
* Returned `lifecycleStatus` must equal `"Active"`.





---

### Step 6: Resource Deletion

**Goal**: Remove the created resource.

1. **Operation**: Delete the TMF Object with the `TMFDelete()` method.
2. **Payload Data**: None.
3. **Verifications**:
* **HTTP Status Code**: Must equal `204 No Content`.
* **Body Integrity**: Response body must be empty.



---

### Step 7: Negative Retrieval Test (Deletion Verification)

**Goal**: Confirm that querying a deleted resource returns a proper error code.

1. **Operation**: Try to retrieve the TMF Object with the `TMFGetOne()` method.
2. **Payload Data**: The id used in the retrieval operation is the one returned in Step 1, `Context.targetId`.
3. **Verifications**:
* **HTTP Status Code**: Must equal `404 Not Found`.



---

### Test Execution Summary Rules

The test harness runner must log each step's execution with the following format:

```text
[STEP NUMBER] [OPERATION] -> [STATUS: PASS/FAIL]
  - If Failed: Log expected vs actual status code/field values.

```

At the end of execution, calculate and display:

1. Total Steps Run
2. Total Passed Steps
3. Total Failed Steps
4. Detailed list of non-compliant assertions (if any).