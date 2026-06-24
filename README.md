# crossplane-shift-infra-left

Shifting infrastructure to left using Crossplane

from composites ==>functions==>compositeworkload

functions (template from developer)

Create this composite resource definition (XRD) to define the schema of the new App composite resource (XR).
---composites/deployment

Create this composition function to install templated YAML support:
---functions/deployment.yaml

Configure the composition : A composition tells Crossplane what functions to call when you create or update a composite resource (XR).
---compositionworkload/composite-instructor.yaml

Use the custom resource: Crossplane now understands App custom resources. Create an App
--deployments/app-deployment.yaml

========managed resources=============

install provider ==>crossplaneprovider(Provider)==>clusterprovider(ClusterProviderConfig)==>

NB:
clusterprovider: A provider configuration customizes the settings of the AWS Provider(All providers need a configuration to tell them where to load credentials).

Creating composite resources requires a Composition and a CompositeResourceDefinition (XRD).


========================Operations=======================
Operations: Operations run function pipelines to perform tasks that don’t fit the typical resource creation pattern - like certificate monitoring, rolling upgrades, or scheduled maintenance.

 #  #  #  # commands
--run kubectl get xrd to get definition