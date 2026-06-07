# Spring Boot Internals — Interview Deep Dive

## Bean Lifecycle (Complete Sequence)

```
1. ApplicationContext starts
2. BeanDefinition loaded (component scan / @Bean / XML)
3. BeanFactoryPostProcessor runs (can modify bean definitions)
4. Bean instantiated (constructor called)
5. BeanPostProcessor.postProcessBeforeInitialization()
6. @PostConstruct / InitializingBean.afterPropertiesSet()
7. BeanPostProcessor.postProcessAfterInitialization()
   → AOP proxy created HERE (this is when @Transactional wraps the bean)
8. Bean ready for use in ApplicationContext
9. Application shutdown:
   → @PreDestroy / DisposableBean.destroy()
   → ApplicationContext.close()
```

## @Transactional Deep Dive

### All Propagation Behaviors
```java
@Transactional(propagation = Propagation.REQUIRED)    // default — join or create
@Transactional(propagation = Propagation.REQUIRES_NEW) // always create new, suspend existing
@Transactional(propagation = Propagation.SUPPORTS)     // join if exists, else no-tx
@Transactional(propagation = Propagation.MANDATORY)    // must have existing, else exception
@Transactional(propagation = Propagation.NOT_SUPPORTED)// suspend existing, run without tx
@Transactional(propagation = Propagation.NEVER)        // throw if existing tx exists
@Transactional(propagation = Propagation.NESTED)       // savepoint within existing tx
```

### Real Fintech Example: When REQUIRES_NEW Matters
```java
@Service
public class OrderService {

    @Transactional  // outer transaction
    public void processOrder(Order order) {
        orderRepo.save(order);  // saved in outer tx
        try {
            auditService.logOrderCreated(order);  // what if this throws?
        } catch (Exception e) {
            // outer tx still committed — order saved
        }
    }
}

@Service
public class AuditService {

    @Transactional(propagation = Propagation.REQUIRES_NEW)
    public void logOrderCreated(Order order) {
        // This runs in its own transaction
        // If it fails: only this audit log rolls back
        // The outer order transaction is NOT affected
        auditRepo.save(new AuditLog(order));
    }
}
```

### @Transactional Isolation Levels and Fintech Use Cases
```java
// For reading market data (ok with stale reads)
@Transactional(isolation = Isolation.READ_COMMITTED)

// For portfolio holdings (must not see uncommitted changes from other txns)
@Transactional(isolation = Isolation.REPEATABLE_READ)

// For settlement reconciliation (absolute consistency required)
@Transactional(isolation = Isolation.SERIALIZABLE)
// Warning: SERIALIZABLE has high overhead — use only where necessary
```

## Spring Security Internals

### OAuth2 Resource Server (Your JWT/OAuth2 experience)
```java
@Configuration
@EnableWebSecurity
public class SecurityConfig {

    @Bean
    public SecurityFilterChain filterChain(HttpSecurity http) throws Exception {
        http
            .authorizeHttpRequests(auth -> auth
                .requestMatchers("/health", "/metrics").permitAll()
                .requestMatchers("/api/admin/**").hasRole("ADMIN")
                .anyRequest().authenticated()
            )
            .oauth2ResourceServer(oauth2 -> oauth2
                .jwt(jwt -> jwt.decoder(jwtDecoder()))
            )
            .sessionManagement(session -> session
                .sessionCreationPolicy(SessionCreationPolicy.STATELESS)
            );
        return http.build();
    }

    @Bean
    public JwtDecoder jwtDecoder() {
        // Your Trading API Portal OAuth flow produces JWTs
        // Validate: signature, expiry, issuer, audience
        return NimbusJwtDecoder.withPublicKey(rsaPublicKey).build();
    }
}

// Your Trading API Portal auth flow (SHA-256 based):
// api_key → request_token → SHA-256(api_key + request_token + api_secret) → access_token
// This is a simplified version of Zerodha Kite's auth flow
```

## Spring AOP

### How the Proxy Works
```java
// Your @Transactional annotated service
@Service
public class OrderService {
    @Transactional
    public void createOrder(Order o) { ... }
}

// What Spring creates at startup (simplified):
OrderService proxy = Proxy.newProxyInstance(
    OrderService.class.getClassLoader(),
    new Class[]{OrderService.class},
    (p, method, args) -> {
        if (method.isAnnotationPresent(Transactional.class)) {
            // begin transaction
            try {
                Object result = method.invoke(target, args);
                // commit transaction
                return result;
            } catch (Exception e) {
                // rollback transaction
                throw e;
            }
        }
        return method.invoke(target, args);
    }
);
```

### Custom AOP for Request Logging (Practical Example)
```java
@Aspect
@Component
public class RequestLoggingAspect {

    @Around("@annotation(org.springframework.web.bind.annotation.RequestMapping)")
    public Object logRequest(ProceedingJoinPoint pjp) throws Throwable {
        String method = pjp.getSignature().toShortString();
        long start = System.currentTimeMillis();
        try {
            Object result = pjp.proceed();
            long elapsed = System.currentTimeMillis() - start;
            log.info("method={} elapsed={}ms status=SUCCESS", method, elapsed);
            return result;
        } catch (Throwable t) {
            long elapsed = System.currentTimeMillis() - start;
            log.error("method={} elapsed={}ms status=ERROR error={}", method, elapsed, t.getMessage());
            throw t;
        }
    }
}
```
This is exactly what you'd build for your JM Financial trading APIs — and Grafana would capture these metrics.

## Spring Boot Autoconfiguration — How It Works

```java
// spring-autoconfigure-metadata.properties:
// org.springframework.boot.autoconfigure.data.redis.RedisAutoConfiguration=

@Configuration(proxyBeanMethods = false)
@ConditionalOnClass(RedisOperations.class)  // only if Lettuce/Jedis is on classpath
@EnableConfigurationProperties(RedisProperties.class)
@Import({ LettuceConnectionConfiguration.class, JedisConnectionConfiguration.class })
public class RedisAutoConfiguration {

    @Bean
    @ConditionalOnMissingBean(name = "redisTemplate")  // only if you haven't defined your own
    @ConditionalOnSingleCandidate(RedisConnectionFactory.class)
    public RedisTemplate<Object, Object> redisTemplate(RedisConnectionFactory factory) {
        RedisTemplate<Object, Object> template = new RedisTemplate<>();
        template.setConnectionFactory(factory);
        return template;
    }
}
```

**Interview question:** "How would you disable Redis autoconfiguration?"
```java
@SpringBootApplication(exclude = {RedisAutoConfiguration.class})
// or in application.yml:
// spring.autoconfigure.exclude: org.springframework.boot.autoconfigure.data.redis.RedisAutoConfiguration
```
