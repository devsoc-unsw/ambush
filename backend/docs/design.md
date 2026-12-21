**DESIGN DOCUMENTATION**

Currently backend is split into three parts, krej, service, repository.
Each layer depends on interfaces it defines for the layer below it, so 
tests can use fakes instead of postgres or spicedb. We desire fakes because 
some of the logic cannot be recreated easily with real database instances, for 
example: rolling back when postgres fails but spicedb succeeds. Further, 
krej maps service errors to HTTP status codes. The SpiceDB repository keeps 
relationship rules together, such as writing both directions of the 
role ↔ team link in one request.

user -> frontend -> krej -> service -> repository -> spicedb/postgres