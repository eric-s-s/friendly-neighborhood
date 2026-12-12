Feature: Logging in
  As a neighbor who is not logged in
  I want to submit my username and password
  So that I can use the site as myself

  Background:
    Given a registered neighbor "alice" with password "correct-horse"
    And I am not logged in

  Scenario: Visiting the login page
    When I visit the login page
    Then I should see a login form
    And the form should have a "username" field
    And the form should have a "password" field

  Scenario: Logging in with valid credentials
    When I log in as "alice" with password "correct-horse"
    Then I should be redirected to the home page
    And I should be logged in

  Scenario: My session stays on this site
    When I log in as "alice" with password "correct-horse"
    Then my session should never be sent from other sites

  Scenario: Logging in with the wrong password
    When I log in as "alice" with password "wrong-password"
    Then I should see the login form again
    And I should see the error "Invalid username or password"
    And I should not be logged in

  Scenario: Logging in as an unknown neighbor
    When I log in as "bob" with password "correct-horse"
    Then I should see the error "Invalid username or password"
    And I should not be logged in

  Scenario: Submitting an empty form
    When I log in as "" with password ""
    Then I should see the error "Username and password are required"
    And I should not be logged in
