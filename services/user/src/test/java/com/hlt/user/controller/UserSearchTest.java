package com.hlt.user.controller;

import com.hlt.user.model.entity.Users;
import com.hlt.user.repository.UserRepository;
import com.hlt.user.service.UserService;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.test.web.reactive.server.WebTestClient;
import reactor.core.publisher.Flux;

import java.util.UUID;

import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class UserSearchTest {

    private static final String SEARCH_PATH = "/api/user/searchUser";

    @Mock
    private UserRepository userRepository;

    private WebTestClient client;

    @BeforeEach
    void setUp() {
        client = WebTestClient.bindToController(new UserController(new UserService(userRepository))).build();
    }

    @Test
    void returnsPublicProfilesAndUsesFixedLimit() {
        UUID id = UUID.randomUUID();
        Users user = new Users();
        user.setId(id);
        user.setUsername("test");
        user.setEmail("test@example.test");
        user.setFirstname(" Test ");
        user.setLastname(" Testerov ");
        user.setAvatar("https://example.test/avatar.png");
        user.setBio("Hello");

        Users userWithoutName = new Users();
        userWithoutName.setId(UUID.randomUUID());
        userWithoutName.setUsername("test2");

        when(userRepository.searchByUsername("Tes", 20)).thenReturn(Flux.just(user, userWithoutName));

        client.get()
                .uri(builder -> builder.path(SEARCH_PATH)
                        .queryParam("q", " Tes ")
                        .queryParam("limit", 1)
                        .build())
                .exchange()
                .expectStatus().isOk()
                .expectBody()
                .jsonPath("$.length()").isEqualTo(2)
                .jsonPath("$[0].id").isEqualTo(id.toString())
                .jsonPath("$[0].username").isEqualTo("test")
                .jsonPath("$[0].displayName").isEqualTo("Test Testerov")
                .jsonPath("$[0].avatarUrl").isEqualTo("https://example.test/avatar.png")
                .jsonPath("$[0].bio").isEqualTo("Hello")
                .jsonPath("$[0].email").doesNotHaveJsonPath()
                .jsonPath("$[1].displayName").isEqualTo("test2");

        verify(userRepository).searchByUsername("Tes", 20);
    }

    @Test
    void returnsEmptyArrayWhenNoUsersMatch() {
        when(userRepository.searchByUsername("unknown", 20)).thenReturn(Flux.empty());

        client.get()
                .uri(builder -> builder.path(SEARCH_PATH).queryParam("q", "unknown").build())
                .exchange()
                .expectStatus().isOk()
                .expectBody()
                .jsonPath("$.length()").isEqualTo(0);
    }

    @Test
    void rejectsBlankQueryBeforeAccessingRepository() {
        client.get()
                .uri(builder -> builder.path(SEARCH_PATH).queryParam("q", "   ").build())
                .exchange()
                .expectStatus().isBadRequest();

        verifyNoInteractions(userRepository);
    }

    @Test
    void rejectsMissingQueryBeforeAccessingRepository() {
        client.get()
                .uri(SEARCH_PATH)
                .exchange()
                .expectStatus().isBadRequest();

        verifyNoInteractions(userRepository);
    }
}
