# References

Reading behind these docs, grouped by topic. Many examples are in Java, C# or TypeScript. Take the idea, not the structure.

## Architecture and layers

- [Hexagonal architecture](https://alistair.cockburn.us/hexagonal-architecture/), Alistair Cockburn. Also [Fideloper](https://fideloper.com/hexagonal-architecture), [Medium](https://wkrzywiec.medium.com/ports-adapters-architecture-on-example-19cab9e93be7) and [dev.to](https://dev.to/jofisaes/hexagonal-architecture-ports-and-adapters-1h4m)
- [Layers, ports and adapters, part 3](https://matthiasnoback.nl/2017/08/layers-ports-and-adapters-part-3-ports-and-adapters/)
- [Is layering worth the mapping?](https://blog.ploeh.dk/2012/02/09/IsLayeringWorththeMapping/)
- [At the boundaries, applications are not object-oriented](https://blog.ploeh.dk/2011/05/31/AttheBoundaries,ApplicationsareNotObject-Oriented/)
- [An entity model class for each layer?](https://softwareengineering.stackexchange.com/questions/303478/uncle-bobs-clean-architecture-an-entity-model-class-for-each-layer)
- [Misconceptions of clean architecture](https://discourse.world/h/2017/08/11/Misconceptions-Clean-Architecture)
- [Explaining clean architecture](https://www.oncehub.com/blog/explaining-clean-architecture)
- [Rules to better clean architecture](https://www.ssw.com.au/rules/rules-to-better-clean-architecture)
- [DDD vs clean architecture](https://khalilstemmler.com/articles/software-design-architecture/domain-driven-design-vs-clean-architecture/)
- [A TypeScript stab at clean architecture](https://www.freecodecamp.org/news/a-typescript-stab-at-clean-architecture-b51fbb16a304/)
- [How to code complex applications](https://www.alibabacloud.com/blog/how-to-code-complex-applications-core-java-technology-and-architecture_595506)
- Against layers: [The madness of layered architecture](http://johannesbrodwall.com/2014/07/10/the-madness-of-layered-architecture/), [Why I don't like layered architecture for microservices](https://garywoodfine.com/why-i-dont-like-layered-architecture-for-microservices/)
- [go-clean-arch](https://github.com/alextanhongpin/go-clean-arch), an earlier sample in Go

## Domain-driven design

- [Domain-Driven Design](https://www.amazon.com/Domain-Driven-Design-Tackling-Complexity-Software/dp/0321125215), Eric Evans
- [An introduction to DDD](https://docs.microsoft.com/en-us/archive/msdn-magazine/2009/february/best-practice-an-introduction-to-domain-driven-design), Microsoft. Also [on Medium](https://medium.com/geekculture/an-introduction-to-domain-driven-design-f29fc1877e2a)
- [DDD samples](https://github.com/VaughnVernon/IDDD_Samples), Vaughn Vernon
- [Use case driven vs domain driven](https://stackoverflow.com/questions/3173070/design-methodology-use-case-driven-vs-domain-driven)
- [Decompose by subdomain](https://microservices.io/patterns/decomposition/decompose-by-subdomain.html)
- [Avoiding the BPM monolith with bounded contexts](https://blog.bernd-ruecker.com/avoiding-the-bpm-monolith-when-using-bounded-contexts-d86be6308d8)
- Business rules: [Explicit business rules](https://wiki.c2.com/?ExplicitBusinessRules), [Domain model vs business rules](https://ericnormand.me/podcast/what-is-the-difference-between-a-domain-model-and-business-rules), [Business rules management](https://www2.deloitte.com/content/dam/Deloitte/dk/Documents/Grabngo/Business%20rules%20management_030221.pdf)

## Entities, aggregates and value objects

- [Always-valid domain model](https://enterprisecraftsmanship.com/posts/always-valid-domain-model/)
- [Does DDD promote large aggregates?](https://gedgei.wordpress.com/2016/06/10/does-ddd-promote-large-aggregates/)
- [Aggregation in DDD](https://www.alibabacloud.com/blog/an-in-depth-understanding-of-aggregation-in-domain-driven-design_598034)
- [Why not update several aggregates per transaction](https://softwareengineering.stackexchange.com/questions/356106/ddd-why-is-it-a-bad-practice-to-update-multiple-aggregate-roots-per-transaction)
- [Nested entities through an aggregate root](https://stackoverflow.com/questions/50889425/creating-nested-entities-through-an-aggregate-root-ddd)
- [Polymorphism in an aggregate](https://softwareengineering.stackexchange.com/questions/337616/in-ddd-how-do-i-persist-an-aggregate-containing-polymorphism), [polymorphic children](https://stackoverflow.com/questions/30400317/domain-driven-design-and-working-with-polymorphic-child-entities)
- [DTO vs value object vs POCO](https://enterprisecraftsmanship.com/posts/dto-vs-value-object-vs-poco/)
- [Services and factories](https://archiv.pehapkari.cz/blog/2018/03/28/domain-driven-design-services-factories/)
- Private state: [Go getters](https://go.dev/doc/effective_go#Getters), [private setters](https://softwareengineering.stackexchange.com/questions/429862/why-ddd-models-should-have-private-setters), [private fields](https://stackoverflow.com/questions/35832379/oop-private-field-or-private-property-setter-in-regards-to-ddd), [restoring entities](https://stackoverflow.com/questions/31029981/how-should-i-materialize-ddd-entities-with-private-setters-from-the-persistence), [C# init-only setters](https://docs.microsoft.com/en-us/dotnet/csharp/language-reference/keywords/init), [long constructors](https://stackoverflow.com/questions/43456801/best-practices-for-long-constructors-in-javascript)
- Data and behaviour: [Functions and data are separate](https://wiki.c2.com/?FunctionsAndDataAreSeparate), [Quasi-classes](http://www.idinews.com/quasiClass.pdf), [Functional vs procedural vs OOP](https://scoutapm.com/blog/functional-vs-procedural-vs-oop)
- [Null is evil](https://blog.ndepend.com/null-evil/)

## Services and use cases

- [Domain service vs application service](https://stackoverflow.com/questions/2268699/domain-driven-design-domain-service-application-service)
- [Application services or controllers](https://enterprisecraftsmanship.com/posts/application-services-or-controllers/)
- [Design of a service layer](https://emacsway.github.io/en/service-layer/)
- [Service layer vs business layer](https://stackoverflow.com/questions/4108824/service-layer-vs-business-layer-in-architecting-web-applications)
- [Application services: 10 common doubts](https://blog.arkency.com/application-service-ruby-rails-ddd/)
- [Domain logic patterns](https://www.informit.com/articles/article.aspx?p=1398617&seqNum=4)
- [DDD and hexagonal architecture](https://vaadin.com/blog/ddd-part-3-domain-driven-design-and-the-hexagonal-architecture)
- [Tactical patterns](http://domaindrivendesigns.blogspot.com/2018/11/domain-services-domain-model-domain.html)
- Transaction script: [Fowler](https://martinfowler.com/eaaCatalog/transactionScript.html), [is it an antipattern?](https://stackoverflow.com/questions/16139941/transaction-script-is-antipattern), [vs DDD](http://grahamberrisford.com/AM%202%20Methods%20support/06DesignPatternPairs/Domain%20Driven%20Design%20v.%20Transaction%20script.htm)
- Events: [where to place handlers](https://softwareengineering.stackexchange.com/questions/325996/ddd-where-to-place-domain-event-handlers), [event or application service?](https://softwareengineering.stackexchange.com/questions/168481/how-to-choose-between-using-a-domain-event-or-letting-the-application-layer-orc), [event processors](https://docs.axoniq.io/reference-guide/axon-framework/events/event-processors)

## Repositories and mapping

- [Persistence layer design](https://docs.microsoft.com/en-us/dotnet/architecture/microservices/microservice-ddd-cqrs-patterns/infrastructure-persistence-layer-design), Microsoft
- [Which layer do repositories belong to?](https://softwareengineering.stackexchange.com/questions/396151/which-layer-do-ddd-repositories-belong-to)
- [Repository and factory](https://stackoverflow.com/questions/31528368/ddd-repository-and-factory)
- [The generic repository](http://codebetter.com/gregyoung/2009/01/16/ddd-the-generic-repository/)
- Specification pattern: [applied DDD, part 3](http://www.zankavtaskin.com/2013/10/applied-domain-driven-design-ddd-part-3.html), [with NHibernate](https://davefancher.com/2012/07/03/specifications-expression-trees-and-nhibernate/)
- Can domain code use repositories? [Stack Overflow](https://stackoverflow.com/questions/26930131/can-domain-services-access-repositories), [Google Groups](https://groups.google.com/g/dddcqrs/c/66zbcL97ilk), [existence checks](https://stackoverflow.com/questions/48200345/ddd-where-should-logic-go-that-tests-the-existence-of-an-entity)
- Read models: [as a tactical pattern](http://gorodinski.com/blog/2012/04/25/read-models-as-a-tactical-pattern-in-domain-driven-design-ddd/), [large read-only entities](https://softwareengineering.stackexchange.com/questions/399184/how-to-create-large-readonly-entities-in-ddd)
- Partial updates: [SaveUpdate is a smell](http://codebetter.com/iancooper/2011/04/12/repository-saveupdate-is-a-smell/), [partially initialized entities](https://enterprisecraftsmanship.com/posts/partially-initialized-entities-anti-pattern/), [updating part of an aggregate](https://stackoverflow.com/questions/19407390/domain-driven-design-how-to-handle-updates-for-parts-of-your-aggregrate-roots), [in MVC](https://stackoverflow.com/questions/15329436/partial-updates-for-entities-with-repository-dto-patterns-in-mvc-prepping-for-a), [from a DTO](https://softwareengineering.stackexchange.com/questions/389542/updating-the-db-in-the-repository-from-a-dto-in-a-layered-architecture), [persisting aggregates](https://softwareengineering.stackexchange.com/questions/408385/domain-driven-design-updating-and-persisting-aggregates), [Spring Data](https://www.baeldung.com/spring-data-partial-update)
- DTOs: [Local DTO](https://martinfowler.com/bliki/LocalDTO.html), [The DTO dilemma](https://professionalbeginner.com/the-dto-dilemma), [Repositories and DTOs](https://buildplease.com/pages/repositories-dto/), [mappers](https://khalilstemmler.com/articles/typescript-domain-driven-design/repository-dto-mapper/), [return DTOs or domain models?](https://stackoverflow.com/questions/21554977/should-services-always-return-dtos-or-can-they-also-return-domain-models), [mapping back to an entity](https://softwareengineering.stackexchange.com/questions/267612/when-is-it-appropriate-to-map-a-dto-back-to-its-entity-counterpart/277440), [domain vs entity model](https://softwareengineering.stackexchange.com/questions/404076/domain-vs-entities-model-domain-driven-design-ddd), [in Spring Boot](https://auth0.com/blog/automatically-mapping-dto-to-entity-on-spring-boot-apis/)

## Validation and errors

- [Validation and DDD](https://enterprisecraftsmanship.com/posts/validation-and-ddd/), [Validation in DDD](http://gorodinski.com/blog/2012/05/19/validation-in-domain-driven-design-ddd/), [Validation in DDD and CQRS](https://www.linkedin.com/pulse/validation-ddd-cqrs-luca-briguglia)
- [Email uniqueness as an aggregate invariant](https://enterprisecraftsmanship.com/posts/email-uniqueness-as-aggregate-invariant/)
- [Validation in the domain layer](https://docs.microsoft.com/en-us/dotnet/architecture/microservices/microservice-ddd-cqrs-patterns/domain-model-layer-validations), Microsoft
- [Invariants vs validation rules](https://stackoverflow.com/questions/30190302/what-is-the-difference-between-invariants-and-validation-rules), [validation vs business rules](https://stackoverflow.com/questions/6631280/what-is-the-difference-between-a-validation-rule-and-a-business-rule)
- Where to validate: [business logic](https://softwareengineering.stackexchange.com/questions/270607/where-should-i-place-business-logic-validations), [value objects](https://stackoverflow.com/questions/39224430/should-value-objects-contain-technical-validation-for-input-parameters/39234321), [model or service](https://stackoverflow.com/questions/35934713/validation-in-domain-model-of-domain-service), [with a repository](https://stackoverflow.com/questions/55549616/ddd-using-repository-in-entity-for-validation-before-update), [CQRS commands](https://softwareengineering.stackexchange.com/questions/348337/how-exactly-should-a-cqrs-command-be-validated-and-transformed-to-a-domain-objec)
- [Validation with visitors](https://lostechies.com/jimmybogard/2007/10/24/entity-validation-with-visitors-and-extension-methods/)
- Reporting several errors: [Replace throw with notification](https://martinfowler.com/articles/replaceThrowWithNotification.html), [AggregateError](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/AggregateError), [Formik](https://formik.org/docs/guides/validation)

## Access control and API design

- [Users and permissions in DDD](https://softwareengineering.stackexchange.com/questions/367659/implementing-ddd-users-and-permissions), [access control in DDD](https://stackoverflow.com/questions/23464697/access-control-in-domain-driven-design/23485141#23485141), [avoiding an anemic model](https://softwareengineering.stackexchange.com/questions/71847/with-all-of-these-services-how-can-i-not-be-anemic/71883#71883)
- [Filtering, sorting and pagination](https://www.moesif.com/blog/technical/api-design/REST-API-Design-Filtering-Sorting-and-Pagination/), [RQL](https://github.com/persvr/rql), [json-query](https://www.npmjs.com/package/json-query)
