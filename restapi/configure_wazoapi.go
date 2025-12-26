// This file is safe to edit. Once it exists it will not be overwritten

package restapi

import (
	"crypto/tls"
	"io"
	"net/http"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/oYoshiCo/wazoapi/restapi/operations"
	"github.com/oYoshiCo/wazoapi/restapi/operations/access_features"
	"github.com/oYoshiCo/wazoapi/restapi/operations/agents"
	"github.com/oYoshiCo/wazoapi/restapi/operations/applications"
	"github.com/oYoshiCo/wazoapi/restapi/operations/asterisk"
	"github.com/oYoshiCo/wazoapi/restapi/operations/blocklist"
	"github.com/oYoshiCo/wazoapi/restapi/operations/callfilters"
	"github.com/oYoshiCo/wazoapi/restapi/operations/callpermissions"
	"github.com/oYoshiCo/wazoapi/restapi/operations/callpickups"
	"github.com/oYoshiCo/wazoapi/restapi/operations/conferences"
	"github.com/oYoshiCo/wazoapi/restapi/operations/configuration"
	"github.com/oYoshiCo/wazoapi/restapi/operations/contexts"
	"github.com/oYoshiCo/wazoapi/restapi/operations/devices"
	"github.com/oYoshiCo/wazoapi/restapi/operations/dhcp"
	"github.com/oYoshiCo/wazoapi/restapi/operations/emails"
	"github.com/oYoshiCo/wazoapi/restapi/operations/endpoints"
	"github.com/oYoshiCo/wazoapi/restapi/operations/extensions"
	"github.com/oYoshiCo/wazoapi/restapi/operations/external_apps"
	"github.com/oYoshiCo/wazoapi/restapi/operations/forwards"
	"github.com/oYoshiCo/wazoapi/restapi/operations/funckeys"
	"github.com/oYoshiCo/wazoapi/restapi/operations/groups"
	"github.com/oYoshiCo/wazoapi/restapi/operations/ha"
	"github.com/oYoshiCo/wazoapi/restapi/operations/incalls"
	"github.com/oYoshiCo/wazoapi/restapi/operations/infos"
	"github.com/oYoshiCo/wazoapi/restapi/operations/ingresses"
	"github.com/oYoshiCo/wazoapi/restapi/operations/ivr"
	"github.com/oYoshiCo/wazoapi/restapi/operations/lines"
	"github.com/oYoshiCo/wazoapi/restapi/operations/localization"
	"github.com/oYoshiCo/wazoapi/restapi/operations/meeting_authorizations"
	"github.com/oYoshiCo/wazoapi/restapi/operations/meetings"
	"github.com/oYoshiCo/wazoapi/restapi/operations/moh"
	"github.com/oYoshiCo/wazoapi/restapi/operations/outcalls"
	"github.com/oYoshiCo/wazoapi/restapi/operations/pagings"
	"github.com/oYoshiCo/wazoapi/restapi/operations/parking_lots"
	"github.com/oYoshiCo/wazoapi/restapi/operations/phone_numbers"
	"github.com/oYoshiCo/wazoapi/restapi/operations/provisioning"
	"github.com/oYoshiCo/wazoapi/restapi/operations/queues"
	"github.com/oYoshiCo/wazoapi/restapi/operations/recordings_announcements"
	"github.com/oYoshiCo/wazoapi/restapi/operations/registers"
	"github.com/oYoshiCo/wazoapi/restapi/operations/registrars"
	"github.com/oYoshiCo/wazoapi/restapi/operations/schedules"
	"github.com/oYoshiCo/wazoapi/restapi/operations/sip"
	"github.com/oYoshiCo/wazoapi/restapi/operations/skills"
	"github.com/oYoshiCo/wazoapi/restapi/operations/sounds"
	"github.com/oYoshiCo/wazoapi/restapi/operations/status"
	"github.com/oYoshiCo/wazoapi/restapi/operations/switchboards"
	"github.com/oYoshiCo/wazoapi/restapi/operations/tenants"
	"github.com/oYoshiCo/wazoapi/restapi/operations/timezones"
	"github.com/oYoshiCo/wazoapi/restapi/operations/trunks"
	"github.com/oYoshiCo/wazoapi/restapi/operations/users"
	"github.com/oYoshiCo/wazoapi/restapi/operations/voicemails"
	"github.com/oYoshiCo/wazoapi/restapi/operations/wizard"
)

//go:generate swagger generate server --target ../../wazoapi --name Wazoapi --spec ../wazo-confd.json --principal interface{}

func configureFlags(api *operations.WazoapiAPI) {
	// api.CommandLineOptionsGroups = []swag.CommandLineOptionsGroup{ ... }
}

func configureAPI(api *operations.WazoapiAPI) http.Handler {
	// configure the api here
	api.ServeError = errors.ServeError

	// Set your custom logger if needed. Default one is log.Printf
	// Expected interface func(string, ...interface{})
	//
	// Example:
	// api.Logger = log.Printf

	api.UseSwaggerUI()
	// To continue using redoc as your UI, uncomment the following line
	// api.UseRedoc()

	api.BinConsumer = runtime.ByteStreamConsumer()
	api.CsvConsumer = runtime.ConsumerFunc(func(r io.Reader, target interface{}) error {
		return errors.NotImplemented("csv consumer has not yet been implemented")
	})
	api.JSONConsumer = runtime.JSONConsumer()

	api.BinProducer = runtime.ByteStreamProducer()
	api.CsvProducer = runtime.ProducerFunc(func(w io.Writer, data interface{}) error {
		return errors.NotImplemented("csv producer has not yet been implemented")
	})
	api.JSONProducer = runtime.JSONProducer()

	// Applies when the "X-Auth-Token" header is set
	if api.WazoAuthTokenAuth == nil {
		api.WazoAuthTokenAuth = func(token string) (interface{}, error) {
			return nil, errors.NotImplemented("api key auth (wazo_auth_token) X-Auth-Token from header param [X-Auth-Token] has not yet been implemented")
		}
	}

	// Set your custom authorizer if needed. Default one is security.Authorized()
	// Expected interface runtime.Authorizer
	//
	// Example:
	// api.APIAuthorizer = security.Authorized()

	if api.SwitchboardsDeleteSwitchboardsSwitchboardUUIDHandler == nil {
		api.SwitchboardsDeleteSwitchboardsSwitchboardUUIDHandler = switchboards.DeleteSwitchboardsSwitchboardUUIDHandlerFunc(func(params switchboards.DeleteSwitchboardsSwitchboardUUIDParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation switchboards.DeleteSwitchboardsSwitchboardUUID has not yet been implemented")
		})
	}
	if api.StatusGetStatusHandler == nil {
		api.StatusGetStatusHandler = status.GetStatusHandlerFunc(func(params status.GetStatusParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation status.GetStatus has not yet been implemented")
		})
	}
	if api.SwitchboardsGetSwitchboardsHandler == nil {
		api.SwitchboardsGetSwitchboardsHandler = switchboards.GetSwitchboardsHandlerFunc(func(params switchboards.GetSwitchboardsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation switchboards.GetSwitchboards has not yet been implemented")
		})
	}
	if api.SwitchboardsGetSwitchboardsSwitchboardUUIDHandler == nil {
		api.SwitchboardsGetSwitchboardsSwitchboardUUIDHandler = switchboards.GetSwitchboardsSwitchboardUUIDHandlerFunc(func(params switchboards.GetSwitchboardsSwitchboardUUIDParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation switchboards.GetSwitchboardsSwitchboardUUID has not yet been implemented")
		})
	}
	if api.SwitchboardsPostSwitchboardsHandler == nil {
		api.SwitchboardsPostSwitchboardsHandler = switchboards.PostSwitchboardsHandlerFunc(func(params switchboards.PostSwitchboardsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation switchboards.PostSwitchboards has not yet been implemented")
		})
	}
	if api.SwitchboardsPutSwitchboardsSwitchboardUUIDHandler == nil {
		api.SwitchboardsPutSwitchboardsSwitchboardUUIDHandler = switchboards.PutSwitchboardsSwitchboardUUIDHandlerFunc(func(params switchboards.PutSwitchboardsSwitchboardUUIDParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation switchboards.PutSwitchboardsSwitchboardUUID has not yet been implemented")
		})
	}
	if api.DevicesAssignUnallocatedDeviceTenantHandler == nil {
		api.DevicesAssignUnallocatedDeviceTenantHandler = devices.AssignUnallocatedDeviceTenantHandlerFunc(func(params devices.AssignUnallocatedDeviceTenantParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.AssignUnallocatedDeviceTenant has not yet been implemented")
		})
	}
	if api.SkillsAssociateAgentSkillHandler == nil {
		api.SkillsAssociateAgentSkillHandler = skills.AssociateAgentSkillHandlerFunc(func(params skills.AssociateAgentSkillParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation skills.AssociateAgentSkill has not yet been implemented")
		})
	}
	if api.ConferencesAssociateConferenceExtensionHandler == nil {
		api.ConferencesAssociateConferenceExtensionHandler = conferences.AssociateConferenceExtensionHandlerFunc(func(params conferences.AssociateConferenceExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation conferences.AssociateConferenceExtension has not yet been implemented")
		})
	}
	if api.ContextsAssociateContextContextsHandler == nil {
		api.ContextsAssociateContextContextsHandler = contexts.AssociateContextContextsHandlerFunc(func(params contexts.AssociateContextContextsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation contexts.AssociateContextContexts has not yet been implemented")
		})
	}
	if api.GroupsAssociateGroupCallpermissionHandler == nil {
		api.GroupsAssociateGroupCallpermissionHandler = groups.AssociateGroupCallpermissionHandlerFunc(func(params groups.AssociateGroupCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.AssociateGroupCallpermission has not yet been implemented")
		})
	}
	if api.GroupsAssociateGroupExtensionHandler == nil {
		api.GroupsAssociateGroupExtensionHandler = groups.AssociateGroupExtensionHandlerFunc(func(params groups.AssociateGroupExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.AssociateGroupExtension has not yet been implemented")
		})
	}
	if api.GroupsAssociateGroupScheduleHandler == nil {
		api.GroupsAssociateGroupScheduleHandler = groups.AssociateGroupScheduleHandlerFunc(func(params groups.AssociateGroupScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.AssociateGroupSchedule has not yet been implemented")
		})
	}
	if api.IncallsAssociateIncallExtensionHandler == nil {
		api.IncallsAssociateIncallExtensionHandler = incalls.AssociateIncallExtensionHandlerFunc(func(params incalls.AssociateIncallExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.AssociateIncallExtension has not yet been implemented")
		})
	}
	if api.IncallsAssociateIncallScheduleHandler == nil {
		api.IncallsAssociateIncallScheduleHandler = incalls.AssociateIncallScheduleHandlerFunc(func(params incalls.AssociateIncallScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.AssociateIncallSchedule has not yet been implemented")
		})
	}
	if api.LinesAssociateLineApplicationHandler == nil {
		api.LinesAssociateLineApplicationHandler = lines.AssociateLineApplicationHandlerFunc(func(params lines.AssociateLineApplicationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.AssociateLineApplication has not yet been implemented")
		})
	}
	if api.LinesAssociateLineDeviceHandler == nil {
		api.LinesAssociateLineDeviceHandler = lines.AssociateLineDeviceHandlerFunc(func(params lines.AssociateLineDeviceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.AssociateLineDevice has not yet been implemented")
		})
	}
	if api.LinesAssociateLineEndpointCustomHandler == nil {
		api.LinesAssociateLineEndpointCustomHandler = lines.AssociateLineEndpointCustomHandlerFunc(func(params lines.AssociateLineEndpointCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.AssociateLineEndpointCustom has not yet been implemented")
		})
	}
	if api.LinesAssociateLineEndpointSccpHandler == nil {
		api.LinesAssociateLineEndpointSccpHandler = lines.AssociateLineEndpointSccpHandlerFunc(func(params lines.AssociateLineEndpointSccpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.AssociateLineEndpointSccp has not yet been implemented")
		})
	}
	if api.LinesAssociateLineEndpointSipHandler == nil {
		api.LinesAssociateLineEndpointSipHandler = lines.AssociateLineEndpointSipHandlerFunc(func(params lines.AssociateLineEndpointSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.AssociateLineEndpointSip has not yet been implemented")
		})
	}
	if api.LinesAssociateLineExtensionHandler == nil {
		api.LinesAssociateLineExtensionHandler = lines.AssociateLineExtensionHandlerFunc(func(params lines.AssociateLineExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.AssociateLineExtension has not yet been implemented")
		})
	}
	if api.OutcallsAssociateOutcallCallpermissionHandler == nil {
		api.OutcallsAssociateOutcallCallpermissionHandler = outcalls.AssociateOutcallCallpermissionHandlerFunc(func(params outcalls.AssociateOutcallCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.AssociateOutcallCallpermission has not yet been implemented")
		})
	}
	if api.OutcallsAssociateOutcallExtensionHandler == nil {
		api.OutcallsAssociateOutcallExtensionHandler = outcalls.AssociateOutcallExtensionHandlerFunc(func(params outcalls.AssociateOutcallExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.AssociateOutcallExtension has not yet been implemented")
		})
	}
	if api.OutcallsAssociateOutcallScheduleHandler == nil {
		api.OutcallsAssociateOutcallScheduleHandler = outcalls.AssociateOutcallScheduleHandlerFunc(func(params outcalls.AssociateOutcallScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.AssociateOutcallSchedule has not yet been implemented")
		})
	}
	if api.OutcallsAssociateOutcallTrunksHandler == nil {
		api.OutcallsAssociateOutcallTrunksHandler = outcalls.AssociateOutcallTrunksHandlerFunc(func(params outcalls.AssociateOutcallTrunksParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.AssociateOutcallTrunks has not yet been implemented")
		})
	}
	if api.ParkingLotsAssociateParkingLotExtensionHandler == nil {
		api.ParkingLotsAssociateParkingLotExtensionHandler = parking_lots.AssociateParkingLotExtensionHandlerFunc(func(params parking_lots.AssociateParkingLotExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation parking_lots.AssociateParkingLotExtension has not yet been implemented")
		})
	}
	if api.QueuesAssociateQueueExtensionHandler == nil {
		api.QueuesAssociateQueueExtensionHandler = queues.AssociateQueueExtensionHandlerFunc(func(params queues.AssociateQueueExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.AssociateQueueExtension has not yet been implemented")
		})
	}
	if api.QueuesAssociateQueueScheduleHandler == nil {
		api.QueuesAssociateQueueScheduleHandler = queues.AssociateQueueScheduleHandlerFunc(func(params queues.AssociateQueueScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.AssociateQueueSchedule has not yet been implemented")
		})
	}
	if api.TrunksAssociateTrunkEndpointCustomHandler == nil {
		api.TrunksAssociateTrunkEndpointCustomHandler = trunks.AssociateTrunkEndpointCustomHandlerFunc(func(params trunks.AssociateTrunkEndpointCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.AssociateTrunkEndpointCustom has not yet been implemented")
		})
	}
	if api.TrunksAssociateTrunkEndpointIaxHandler == nil {
		api.TrunksAssociateTrunkEndpointIaxHandler = trunks.AssociateTrunkEndpointIaxHandlerFunc(func(params trunks.AssociateTrunkEndpointIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.AssociateTrunkEndpointIax has not yet been implemented")
		})
	}
	if api.TrunksAssociateTrunkEndpointSipHandler == nil {
		api.TrunksAssociateTrunkEndpointSipHandler = trunks.AssociateTrunkEndpointSipHandlerFunc(func(params trunks.AssociateTrunkEndpointSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.AssociateTrunkEndpointSip has not yet been implemented")
		})
	}
	if api.TrunksAssociateTrunkRegisterIaxHandler == nil {
		api.TrunksAssociateTrunkRegisterIaxHandler = trunks.AssociateTrunkRegisterIaxHandlerFunc(func(params trunks.AssociateTrunkRegisterIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.AssociateTrunkRegisterIax has not yet been implemented")
		})
	}
	if api.UsersAssociateUserAgentHandler == nil {
		api.UsersAssociateUserAgentHandler = users.AssociateUserAgentHandlerFunc(func(params users.AssociateUserAgentParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.AssociateUserAgent has not yet been implemented")
		})
	}
	if api.UsersAssociateUserCallpermissionHandler == nil {
		api.UsersAssociateUserCallpermissionHandler = users.AssociateUserCallpermissionHandlerFunc(func(params users.AssociateUserCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.AssociateUserCallpermission has not yet been implemented")
		})
	}
	if api.FunckeysAssociateUserFuncKeyTemplateHandler == nil {
		api.FunckeysAssociateUserFuncKeyTemplateHandler = funckeys.AssociateUserFuncKeyTemplateHandlerFunc(func(params funckeys.AssociateUserFuncKeyTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.AssociateUserFuncKeyTemplate has not yet been implemented")
		})
	}
	if api.UsersAssociateUserLineHandler == nil {
		api.UsersAssociateUserLineHandler = users.AssociateUserLineHandlerFunc(func(params users.AssociateUserLineParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.AssociateUserLine has not yet been implemented")
		})
	}
	if api.UsersAssociateUserLinesHandler == nil {
		api.UsersAssociateUserLinesHandler = users.AssociateUserLinesHandlerFunc(func(params users.AssociateUserLinesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.AssociateUserLines has not yet been implemented")
		})
	}
	if api.UsersAssociateUserScheduleHandler == nil {
		api.UsersAssociateUserScheduleHandler = users.AssociateUserScheduleHandlerFunc(func(params users.AssociateUserScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.AssociateUserSchedule has not yet been implemented")
		})
	}
	if api.UsersAssociateUserVoicemailHandler == nil {
		api.UsersAssociateUserVoicemailHandler = users.AssociateUserVoicemailHandlerFunc(func(params users.AssociateUserVoicemailParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.AssociateUserVoicemail has not yet been implemented")
		})
	}
	if api.AccessFeaturesCreateAccessFeatureHandler == nil {
		api.AccessFeaturesCreateAccessFeatureHandler = access_features.CreateAccessFeatureHandlerFunc(func(params access_features.CreateAccessFeatureParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation access_features.CreateAccessFeature has not yet been implemented")
		})
	}
	if api.AgentsCreateAgentHandler == nil {
		api.AgentsCreateAgentHandler = agents.CreateAgentHandlerFunc(func(params agents.CreateAgentParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.CreateAgent has not yet been implemented")
		})
	}
	if api.ApplicationsCreateApplicationHandler == nil {
		api.ApplicationsCreateApplicationHandler = applications.CreateApplicationHandlerFunc(func(params applications.CreateApplicationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation applications.CreateApplication has not yet been implemented")
		})
	}
	if api.CallfiltersCreateCallfilterHandler == nil {
		api.CallfiltersCreateCallfilterHandler = callfilters.CreateCallfilterHandlerFunc(func(params callfilters.CreateCallfilterParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.CreateCallfilter has not yet been implemented")
		})
	}
	if api.CallpermissionsCreateCallpermissionHandler == nil {
		api.CallpermissionsCreateCallpermissionHandler = callpermissions.CreateCallpermissionHandlerFunc(func(params callpermissions.CreateCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpermissions.CreateCallpermission has not yet been implemented")
		})
	}
	if api.CallpickupsCreateCallpickupHandler == nil {
		api.CallpickupsCreateCallpickupHandler = callpickups.CreateCallpickupHandlerFunc(func(params callpickups.CreateCallpickupParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.CreateCallpickup has not yet been implemented")
		})
	}
	if api.ConferencesCreateConferenceHandler == nil {
		api.ConferencesCreateConferenceHandler = conferences.CreateConferenceHandlerFunc(func(params conferences.CreateConferenceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation conferences.CreateConference has not yet been implemented")
		})
	}
	if api.ContextsCreateContextHandler == nil {
		api.ContextsCreateContextHandler = contexts.CreateContextHandlerFunc(func(params contexts.CreateContextParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation contexts.CreateContext has not yet been implemented")
		})
	}
	if api.DevicesCreateDeviceHandler == nil {
		api.DevicesCreateDeviceHandler = devices.CreateDeviceHandlerFunc(func(params devices.CreateDeviceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.CreateDevice has not yet been implemented")
		})
	}
	if api.EndpointsCreateEndpointCustomHandler == nil {
		api.EndpointsCreateEndpointCustomHandler = endpoints.CreateEndpointCustomHandlerFunc(func(params endpoints.CreateEndpointCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.CreateEndpointCustom has not yet been implemented")
		})
	}
	if api.EndpointsCreateEndpointIaxHandler == nil {
		api.EndpointsCreateEndpointIaxHandler = endpoints.CreateEndpointIaxHandlerFunc(func(params endpoints.CreateEndpointIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.CreateEndpointIax has not yet been implemented")
		})
	}
	if api.EndpointsCreateEndpointSccpHandler == nil {
		api.EndpointsCreateEndpointSccpHandler = endpoints.CreateEndpointSccpHandlerFunc(func(params endpoints.CreateEndpointSccpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.CreateEndpointSccp has not yet been implemented")
		})
	}
	if api.EndpointsCreateEndpointSipHandler == nil {
		api.EndpointsCreateEndpointSipHandler = endpoints.CreateEndpointSipHandlerFunc(func(params endpoints.CreateEndpointSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.CreateEndpointSip has not yet been implemented")
		})
	}
	if api.EndpointsCreateEndpointSipTemplateHandler == nil {
		api.EndpointsCreateEndpointSipTemplateHandler = endpoints.CreateEndpointSipTemplateHandlerFunc(func(params endpoints.CreateEndpointSipTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.CreateEndpointSipTemplate has not yet been implemented")
		})
	}
	if api.ExtensionsCreateExtensionHandler == nil {
		api.ExtensionsCreateExtensionHandler = extensions.CreateExtensionHandlerFunc(func(params extensions.CreateExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.CreateExtension has not yet been implemented")
		})
	}
	if api.ExternalAppsCreateExternalAppHandler == nil {
		api.ExternalAppsCreateExternalAppHandler = external_apps.CreateExternalAppHandlerFunc(func(params external_apps.CreateExternalAppParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.CreateExternalApp has not yet been implemented")
		})
	}
	if api.FunckeysCreateFuncKeyTemplateHandler == nil {
		api.FunckeysCreateFuncKeyTemplateHandler = funckeys.CreateFuncKeyTemplateHandlerFunc(func(params funckeys.CreateFuncKeyTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.CreateFuncKeyTemplate has not yet been implemented")
		})
	}
	if api.GroupsCreateGroupHandler == nil {
		api.GroupsCreateGroupHandler = groups.CreateGroupHandlerFunc(func(params groups.CreateGroupParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.CreateGroup has not yet been implemented")
		})
	}
	if api.MeetingAuthorizationsCreateGuestMeetingAuthorizationHandler == nil {
		api.MeetingAuthorizationsCreateGuestMeetingAuthorizationHandler = meeting_authorizations.CreateGuestMeetingAuthorizationHandlerFunc(func(params meeting_authorizations.CreateGuestMeetingAuthorizationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meeting_authorizations.CreateGuestMeetingAuthorization has not yet been implemented")
		})
	}
	if api.IngressesCreateHTTPIngressHandler == nil {
		api.IngressesCreateHTTPIngressHandler = ingresses.CreateHTTPIngressHandlerFunc(func(params ingresses.CreateHTTPIngressParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ingresses.CreateHTTPIngress has not yet been implemented")
		})
	}
	if api.IncallsCreateIncallHandler == nil {
		api.IncallsCreateIncallHandler = incalls.CreateIncallHandlerFunc(func(params incalls.CreateIncallParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.CreateIncall has not yet been implemented")
		})
	}
	if api.IvrCreateIvrHandler == nil {
		api.IvrCreateIvrHandler = ivr.CreateIvrHandlerFunc(func(params ivr.CreateIvrParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ivr.CreateIvr has not yet been implemented")
		})
	}
	if api.LinesCreateLineHandler == nil {
		api.LinesCreateLineHandler = lines.CreateLineHandlerFunc(func(params lines.CreateLineParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.CreateLine has not yet been implemented")
		})
	}
	if api.ExtensionsCreateLineExtensionHandler == nil {
		api.ExtensionsCreateLineExtensionHandler = extensions.CreateLineExtensionHandlerFunc(func(params extensions.CreateLineExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.CreateLineExtension has not yet been implemented")
		})
	}
	if api.MeetingsCreateMeetingHandler == nil {
		api.MeetingsCreateMeetingHandler = meetings.CreateMeetingHandlerFunc(func(params meetings.CreateMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.CreateMeeting has not yet been implemented")
		})
	}
	if api.MohCreateMohHandler == nil {
		api.MohCreateMohHandler = moh.CreateMohHandlerFunc(func(params moh.CreateMohParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation moh.CreateMoh has not yet been implemented")
		})
	}
	if api.OutcallsCreateOutcallHandler == nil {
		api.OutcallsCreateOutcallHandler = outcalls.CreateOutcallHandlerFunc(func(params outcalls.CreateOutcallParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.CreateOutcall has not yet been implemented")
		})
	}
	if api.PagingsCreatePagingHandler == nil {
		api.PagingsCreatePagingHandler = pagings.CreatePagingHandlerFunc(func(params pagings.CreatePagingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation pagings.CreatePaging has not yet been implemented")
		})
	}
	if api.ParkingLotsCreateParkingLotHandler == nil {
		api.ParkingLotsCreateParkingLotHandler = parking_lots.CreateParkingLotHandlerFunc(func(params parking_lots.CreateParkingLotParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation parking_lots.CreateParkingLot has not yet been implemented")
		})
	}
	if api.PhoneNumbersCreatePhoneNumberHandler == nil {
		api.PhoneNumbersCreatePhoneNumberHandler = phone_numbers.CreatePhoneNumberHandlerFunc(func(params phone_numbers.CreatePhoneNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation phone_numbers.CreatePhoneNumber has not yet been implemented")
		})
	}
	if api.PhoneNumbersCreatePhoneNumbersRangeHandler == nil {
		api.PhoneNumbersCreatePhoneNumbersRangeHandler = phone_numbers.CreatePhoneNumbersRangeHandlerFunc(func(params phone_numbers.CreatePhoneNumbersRangeParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation phone_numbers.CreatePhoneNumbersRange has not yet been implemented")
		})
	}
	if api.QueuesCreateQueueHandler == nil {
		api.QueuesCreateQueueHandler = queues.CreateQueueHandlerFunc(func(params queues.CreateQueueParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.CreateQueue has not yet been implemented")
		})
	}
	if api.RegistersCreateRegisterIaxHandler == nil {
		api.RegistersCreateRegisterIaxHandler = registers.CreateRegisterIaxHandlerFunc(func(params registers.CreateRegisterIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registers.CreateRegisterIax has not yet been implemented")
		})
	}
	if api.RegistrarsCreateRegistrarHandler == nil {
		api.RegistrarsCreateRegistrarHandler = registrars.CreateRegistrarHandlerFunc(func(params registrars.CreateRegistrarParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registrars.CreateRegistrar has not yet been implemented")
		})
	}
	if api.SchedulesCreateScheduleHandler == nil {
		api.SchedulesCreateScheduleHandler = schedules.CreateScheduleHandlerFunc(func(params schedules.CreateScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation schedules.CreateSchedule has not yet been implemented")
		})
	}
	if api.SipCreateSipTransportHandler == nil {
		api.SipCreateSipTransportHandler = sip.CreateSipTransportHandlerFunc(func(params sip.CreateSipTransportParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.CreateSipTransport has not yet been implemented")
		})
	}
	if api.AgentsCreateSkillHandler == nil {
		api.AgentsCreateSkillHandler = agents.CreateSkillHandlerFunc(func(params agents.CreateSkillParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.CreateSkill has not yet been implemented")
		})
	}
	if api.QueuesCreateSkillRuleHandler == nil {
		api.QueuesCreateSkillRuleHandler = queues.CreateSkillRuleHandlerFunc(func(params queues.CreateSkillRuleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.CreateSkillRule has not yet been implemented")
		})
	}
	if api.SoundsCreateSoundsHandler == nil {
		api.SoundsCreateSoundsHandler = sounds.CreateSoundsHandlerFunc(func(params sounds.CreateSoundsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sounds.CreateSounds has not yet been implemented")
		})
	}
	if api.TrunksCreateTrunkHandler == nil {
		api.TrunksCreateTrunkHandler = trunks.CreateTrunkHandlerFunc(func(params trunks.CreateTrunkParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.CreateTrunk has not yet been implemented")
		})
	}
	if api.UsersCreateUserHandler == nil {
		api.UsersCreateUserHandler = users.CreateUserHandlerFunc(func(params users.CreateUserParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.CreateUser has not yet been implemented")
		})
	}
	if api.ExternalAppsCreateUserExternalAppHandler == nil {
		api.ExternalAppsCreateUserExternalAppHandler = external_apps.CreateUserExternalAppHandlerFunc(func(params external_apps.CreateUserExternalAppParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.CreateUserExternalApp has not yet been implemented")
		})
	}
	if api.MeetingsCreateUserMeetingHandler == nil {
		api.MeetingsCreateUserMeetingHandler = meetings.CreateUserMeetingHandlerFunc(func(params meetings.CreateUserMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.CreateUserMeeting has not yet been implemented")
		})
	}
	if api.UsersCreateUserVoicemailHandler == nil {
		api.UsersCreateUserVoicemailHandler = users.CreateUserVoicemailHandlerFunc(func(params users.CreateUserVoicemailParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.CreateUserVoicemail has not yet been implemented")
		})
	}
	if api.BlocklistCreateUsersMeBlocklistNumberHandler == nil {
		api.BlocklistCreateUsersMeBlocklistNumberHandler = blocklist.CreateUsersMeBlocklistNumberHandlerFunc(func(params blocklist.CreateUsersMeBlocklistNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.CreateUsersMeBlocklistNumber has not yet been implemented")
		})
	}
	if api.VoicemailsCreateVoicemailHandler == nil {
		api.VoicemailsCreateVoicemailHandler = voicemails.CreateVoicemailHandlerFunc(func(params voicemails.CreateVoicemailParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation voicemails.CreateVoicemail has not yet been implemented")
		})
	}
	if api.AccessFeaturesDeleteAccessFeatureHandler == nil {
		api.AccessFeaturesDeleteAccessFeatureHandler = access_features.DeleteAccessFeatureHandlerFunc(func(params access_features.DeleteAccessFeatureParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation access_features.DeleteAccessFeature has not yet been implemented")
		})
	}
	if api.AgentsDeleteAgentHandler == nil {
		api.AgentsDeleteAgentHandler = agents.DeleteAgentHandlerFunc(func(params agents.DeleteAgentParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.DeleteAgent has not yet been implemented")
		})
	}
	if api.ApplicationsDeleteApplicationHandler == nil {
		api.ApplicationsDeleteApplicationHandler = applications.DeleteApplicationHandlerFunc(func(params applications.DeleteApplicationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation applications.DeleteApplication has not yet been implemented")
		})
	}
	if api.CallfiltersDeleteCallfilterHandler == nil {
		api.CallfiltersDeleteCallfilterHandler = callfilters.DeleteCallfilterHandlerFunc(func(params callfilters.DeleteCallfilterParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.DeleteCallfilter has not yet been implemented")
		})
	}
	if api.CallpermissionsDeleteCallpermissionHandler == nil {
		api.CallpermissionsDeleteCallpermissionHandler = callpermissions.DeleteCallpermissionHandlerFunc(func(params callpermissions.DeleteCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpermissions.DeleteCallpermission has not yet been implemented")
		})
	}
	if api.CallpickupsDeleteCallpickupHandler == nil {
		api.CallpickupsDeleteCallpickupHandler = callpickups.DeleteCallpickupHandlerFunc(func(params callpickups.DeleteCallpickupParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.DeleteCallpickup has not yet been implemented")
		})
	}
	if api.ConferencesDeleteConferenceHandler == nil {
		api.ConferencesDeleteConferenceHandler = conferences.DeleteConferenceHandlerFunc(func(params conferences.DeleteConferenceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation conferences.DeleteConference has not yet been implemented")
		})
	}
	if api.ContextsDeleteContextHandler == nil {
		api.ContextsDeleteContextHandler = contexts.DeleteContextHandlerFunc(func(params contexts.DeleteContextParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation contexts.DeleteContext has not yet been implemented")
		})
	}
	if api.DevicesDeleteDeviceHandler == nil {
		api.DevicesDeleteDeviceHandler = devices.DeleteDeviceHandlerFunc(func(params devices.DeleteDeviceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.DeleteDevice has not yet been implemented")
		})
	}
	if api.EndpointsDeleteEndpointCustomHandler == nil {
		api.EndpointsDeleteEndpointCustomHandler = endpoints.DeleteEndpointCustomHandlerFunc(func(params endpoints.DeleteEndpointCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.DeleteEndpointCustom has not yet been implemented")
		})
	}
	if api.EndpointsDeleteEndpointIaxHandler == nil {
		api.EndpointsDeleteEndpointIaxHandler = endpoints.DeleteEndpointIaxHandlerFunc(func(params endpoints.DeleteEndpointIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.DeleteEndpointIax has not yet been implemented")
		})
	}
	if api.EndpointsDeleteEndpointSccpHandler == nil {
		api.EndpointsDeleteEndpointSccpHandler = endpoints.DeleteEndpointSccpHandlerFunc(func(params endpoints.DeleteEndpointSccpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.DeleteEndpointSccp has not yet been implemented")
		})
	}
	if api.EndpointsDeleteEndpointSipHandler == nil {
		api.EndpointsDeleteEndpointSipHandler = endpoints.DeleteEndpointSipHandlerFunc(func(params endpoints.DeleteEndpointSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.DeleteEndpointSip has not yet been implemented")
		})
	}
	if api.EndpointsDeleteEndpointSipTemplateHandler == nil {
		api.EndpointsDeleteEndpointSipTemplateHandler = endpoints.DeleteEndpointSipTemplateHandlerFunc(func(params endpoints.DeleteEndpointSipTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.DeleteEndpointSipTemplate has not yet been implemented")
		})
	}
	if api.ExtensionsDeleteExtensionHandler == nil {
		api.ExtensionsDeleteExtensionHandler = extensions.DeleteExtensionHandlerFunc(func(params extensions.DeleteExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.DeleteExtension has not yet been implemented")
		})
	}
	if api.ExternalAppsDeleteExternalAppHandler == nil {
		api.ExternalAppsDeleteExternalAppHandler = external_apps.DeleteExternalAppHandlerFunc(func(params external_apps.DeleteExternalAppParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.DeleteExternalApp has not yet been implemented")
		})
	}
	if api.FunckeysDeleteFuncKeyHandler == nil {
		api.FunckeysDeleteFuncKeyHandler = funckeys.DeleteFuncKeyHandlerFunc(func(params funckeys.DeleteFuncKeyParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.DeleteFuncKey has not yet been implemented")
		})
	}
	if api.FunckeysDeleteFuncKeyTemplateHandler == nil {
		api.FunckeysDeleteFuncKeyTemplateHandler = funckeys.DeleteFuncKeyTemplateHandlerFunc(func(params funckeys.DeleteFuncKeyTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.DeleteFuncKeyTemplate has not yet been implemented")
		})
	}
	if api.GroupsDeleteGroupHandler == nil {
		api.GroupsDeleteGroupHandler = groups.DeleteGroupHandlerFunc(func(params groups.DeleteGroupParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.DeleteGroup has not yet been implemented")
		})
	}
	if api.IngressesDeleteHTTPIngressHandler == nil {
		api.IngressesDeleteHTTPIngressHandler = ingresses.DeleteHTTPIngressHandlerFunc(func(params ingresses.DeleteHTTPIngressParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ingresses.DeleteHTTPIngress has not yet been implemented")
		})
	}
	if api.IncallsDeleteIncallHandler == nil {
		api.IncallsDeleteIncallHandler = incalls.DeleteIncallHandlerFunc(func(params incalls.DeleteIncallParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.DeleteIncall has not yet been implemented")
		})
	}
	if api.IvrDeleteIvrHandler == nil {
		api.IvrDeleteIvrHandler = ivr.DeleteIvrHandlerFunc(func(params ivr.DeleteIvrParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ivr.DeleteIvr has not yet been implemented")
		})
	}
	if api.LinesDeleteLineHandler == nil {
		api.LinesDeleteLineHandler = lines.DeleteLineHandlerFunc(func(params lines.DeleteLineParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.DeleteLine has not yet been implemented")
		})
	}
	if api.MeetingsDeleteMeetingHandler == nil {
		api.MeetingsDeleteMeetingHandler = meetings.DeleteMeetingHandlerFunc(func(params meetings.DeleteMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.DeleteMeeting has not yet been implemented")
		})
	}
	if api.MohDeleteMohHandler == nil {
		api.MohDeleteMohHandler = moh.DeleteMohHandlerFunc(func(params moh.DeleteMohParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation moh.DeleteMoh has not yet been implemented")
		})
	}
	if api.MohDeleteMohFilesHandler == nil {
		api.MohDeleteMohFilesHandler = moh.DeleteMohFilesHandlerFunc(func(params moh.DeleteMohFilesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation moh.DeleteMohFiles has not yet been implemented")
		})
	}
	if api.OutcallsDeleteOutcallHandler == nil {
		api.OutcallsDeleteOutcallHandler = outcalls.DeleteOutcallHandlerFunc(func(params outcalls.DeleteOutcallParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.DeleteOutcall has not yet been implemented")
		})
	}
	if api.PagingsDeletePagingHandler == nil {
		api.PagingsDeletePagingHandler = pagings.DeletePagingHandlerFunc(func(params pagings.DeletePagingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation pagings.DeletePaging has not yet been implemented")
		})
	}
	if api.ParkingLotsDeleteParkingLotHandler == nil {
		api.ParkingLotsDeleteParkingLotHandler = parking_lots.DeleteParkingLotHandlerFunc(func(params parking_lots.DeleteParkingLotParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation parking_lots.DeleteParkingLot has not yet been implemented")
		})
	}
	if api.PhoneNumbersDeletePhoneNumberHandler == nil {
		api.PhoneNumbersDeletePhoneNumberHandler = phone_numbers.DeletePhoneNumberHandlerFunc(func(params phone_numbers.DeletePhoneNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation phone_numbers.DeletePhoneNumber has not yet been implemented")
		})
	}
	if api.QueuesDeleteQueueHandler == nil {
		api.QueuesDeleteQueueHandler = queues.DeleteQueueHandlerFunc(func(params queues.DeleteQueueParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.DeleteQueue has not yet been implemented")
		})
	}
	if api.RegistersDeleteRegisterIaxHandler == nil {
		api.RegistersDeleteRegisterIaxHandler = registers.DeleteRegisterIaxHandlerFunc(func(params registers.DeleteRegisterIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registers.DeleteRegisterIax has not yet been implemented")
		})
	}
	if api.RegistrarsDeleteRegistrarHandler == nil {
		api.RegistrarsDeleteRegistrarHandler = registrars.DeleteRegistrarHandlerFunc(func(params registrars.DeleteRegistrarParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registrars.DeleteRegistrar has not yet been implemented")
		})
	}
	if api.SchedulesDeleteScheduleHandler == nil {
		api.SchedulesDeleteScheduleHandler = schedules.DeleteScheduleHandlerFunc(func(params schedules.DeleteScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation schedules.DeleteSchedule has not yet been implemented")
		})
	}
	if api.SipDeleteSipTransportHandler == nil {
		api.SipDeleteSipTransportHandler = sip.DeleteSipTransportHandlerFunc(func(params sip.DeleteSipTransportParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.DeleteSipTransport has not yet been implemented")
		})
	}
	if api.SkillsDeleteSkillHandler == nil {
		api.SkillsDeleteSkillHandler = skills.DeleteSkillHandlerFunc(func(params skills.DeleteSkillParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation skills.DeleteSkill has not yet been implemented")
		})
	}
	if api.QueuesDeleteSkillRuleHandler == nil {
		api.QueuesDeleteSkillRuleHandler = queues.DeleteSkillRuleHandlerFunc(func(params queues.DeleteSkillRuleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.DeleteSkillRule has not yet been implemented")
		})
	}
	if api.SoundsDeleteSoundsHandler == nil {
		api.SoundsDeleteSoundsHandler = sounds.DeleteSoundsHandlerFunc(func(params sounds.DeleteSoundsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sounds.DeleteSounds has not yet been implemented")
		})
	}
	if api.SoundsDeleteSoundsFilesHandler == nil {
		api.SoundsDeleteSoundsFilesHandler = sounds.DeleteSoundsFilesHandlerFunc(func(params sounds.DeleteSoundsFilesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sounds.DeleteSoundsFiles has not yet been implemented")
		})
	}
	if api.TrunksDeleteTrunkHandler == nil {
		api.TrunksDeleteTrunkHandler = trunks.DeleteTrunkHandlerFunc(func(params trunks.DeleteTrunkParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.DeleteTrunk has not yet been implemented")
		})
	}
	if api.UsersDeleteUserHandler == nil {
		api.UsersDeleteUserHandler = users.DeleteUserHandlerFunc(func(params users.DeleteUserParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.DeleteUser has not yet been implemented")
		})
	}
	if api.ExternalAppsDeleteUserExternalAppHandler == nil {
		api.ExternalAppsDeleteUserExternalAppHandler = external_apps.DeleteUserExternalAppHandlerFunc(func(params external_apps.DeleteUserExternalAppParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.DeleteUserExternalApp has not yet been implemented")
		})
	}
	if api.FunckeysDeleteUserFuncKeyHandler == nil {
		api.FunckeysDeleteUserFuncKeyHandler = funckeys.DeleteUserFuncKeyHandlerFunc(func(params funckeys.DeleteUserFuncKeyParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.DeleteUserFuncKey has not yet been implemented")
		})
	}
	if api.MeetingsDeleteUserMeetingHandler == nil {
		api.MeetingsDeleteUserMeetingHandler = meetings.DeleteUserMeetingHandlerFunc(func(params meetings.DeleteUserMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.DeleteUserMeeting has not yet been implemented")
		})
	}
	if api.MeetingAuthorizationsDeleteUserMeetingAuthorizationHandler == nil {
		api.MeetingAuthorizationsDeleteUserMeetingAuthorizationHandler = meeting_authorizations.DeleteUserMeetingAuthorizationHandlerFunc(func(params meeting_authorizations.DeleteUserMeetingAuthorizationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meeting_authorizations.DeleteUserMeetingAuthorization has not yet been implemented")
		})
	}
	if api.BlocklistDeleteUsersMeBlocklistNumberHandler == nil {
		api.BlocklistDeleteUsersMeBlocklistNumberHandler = blocklist.DeleteUsersMeBlocklistNumberHandlerFunc(func(params blocklist.DeleteUsersMeBlocklistNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.DeleteUsersMeBlocklistNumber has not yet been implemented")
		})
	}
	if api.VoicemailsDeleteVoicemailHandler == nil {
		api.VoicemailsDeleteVoicemailHandler = voicemails.DeleteVoicemailHandlerFunc(func(params voicemails.DeleteVoicemailParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation voicemails.DeleteVoicemail has not yet been implemented")
		})
	}
	if api.AgentsDissociateAgentQueueHandler == nil {
		api.AgentsDissociateAgentQueueHandler = agents.DissociateAgentQueueHandlerFunc(func(params agents.DissociateAgentQueueParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.DissociateAgentQueue has not yet been implemented")
		})
	}
	if api.SkillsDissociateAgentSkillHandler == nil {
		api.SkillsDissociateAgentSkillHandler = skills.DissociateAgentSkillHandlerFunc(func(params skills.DissociateAgentSkillParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation skills.DissociateAgentSkill has not yet been implemented")
		})
	}
	if api.ConferencesDissociateConferenceExtensionHandler == nil {
		api.ConferencesDissociateConferenceExtensionHandler = conferences.DissociateConferenceExtensionHandlerFunc(func(params conferences.DissociateConferenceExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation conferences.DissociateConferenceExtension has not yet been implemented")
		})
	}
	if api.GroupsDissociateGroupCallpermissionHandler == nil {
		api.GroupsDissociateGroupCallpermissionHandler = groups.DissociateGroupCallpermissionHandlerFunc(func(params groups.DissociateGroupCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.DissociateGroupCallpermission has not yet been implemented")
		})
	}
	if api.GroupsDissociateGroupExtensionHandler == nil {
		api.GroupsDissociateGroupExtensionHandler = groups.DissociateGroupExtensionHandlerFunc(func(params groups.DissociateGroupExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.DissociateGroupExtension has not yet been implemented")
		})
	}
	if api.GroupsDissociateGroupScheduleHandler == nil {
		api.GroupsDissociateGroupScheduleHandler = groups.DissociateGroupScheduleHandlerFunc(func(params groups.DissociateGroupScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.DissociateGroupSchedule has not yet been implemented")
		})
	}
	if api.IncallsDissociateIncallExtensionHandler == nil {
		api.IncallsDissociateIncallExtensionHandler = incalls.DissociateIncallExtensionHandlerFunc(func(params incalls.DissociateIncallExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.DissociateIncallExtension has not yet been implemented")
		})
	}
	if api.IncallsDissociateIncallScheduleHandler == nil {
		api.IncallsDissociateIncallScheduleHandler = incalls.DissociateIncallScheduleHandlerFunc(func(params incalls.DissociateIncallScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.DissociateIncallSchedule has not yet been implemented")
		})
	}
	if api.LinesDissociateLineApplicationHandler == nil {
		api.LinesDissociateLineApplicationHandler = lines.DissociateLineApplicationHandlerFunc(func(params lines.DissociateLineApplicationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.DissociateLineApplication has not yet been implemented")
		})
	}
	if api.LinesDissociateLineDeviceHandler == nil {
		api.LinesDissociateLineDeviceHandler = lines.DissociateLineDeviceHandlerFunc(func(params lines.DissociateLineDeviceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.DissociateLineDevice has not yet been implemented")
		})
	}
	if api.LinesDissociateLineEndpointCustomHandler == nil {
		api.LinesDissociateLineEndpointCustomHandler = lines.DissociateLineEndpointCustomHandlerFunc(func(params lines.DissociateLineEndpointCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.DissociateLineEndpointCustom has not yet been implemented")
		})
	}
	if api.LinesDissociateLineEndpointSccpHandler == nil {
		api.LinesDissociateLineEndpointSccpHandler = lines.DissociateLineEndpointSccpHandlerFunc(func(params lines.DissociateLineEndpointSccpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.DissociateLineEndpointSccp has not yet been implemented")
		})
	}
	if api.LinesDissociateLineEndpointSipHandler == nil {
		api.LinesDissociateLineEndpointSipHandler = lines.DissociateLineEndpointSipHandlerFunc(func(params lines.DissociateLineEndpointSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.DissociateLineEndpointSip has not yet been implemented")
		})
	}
	if api.LinesDissociateLineExtensionHandler == nil {
		api.LinesDissociateLineExtensionHandler = lines.DissociateLineExtensionHandlerFunc(func(params lines.DissociateLineExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.DissociateLineExtension has not yet been implemented")
		})
	}
	if api.OutcallsDissociateOutcallCallpermissionHandler == nil {
		api.OutcallsDissociateOutcallCallpermissionHandler = outcalls.DissociateOutcallCallpermissionHandlerFunc(func(params outcalls.DissociateOutcallCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.DissociateOutcallCallpermission has not yet been implemented")
		})
	}
	if api.OutcallsDissociateOutcallExtensionHandler == nil {
		api.OutcallsDissociateOutcallExtensionHandler = outcalls.DissociateOutcallExtensionHandlerFunc(func(params outcalls.DissociateOutcallExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.DissociateOutcallExtension has not yet been implemented")
		})
	}
	if api.OutcallsDissociateOutcallScheduleHandler == nil {
		api.OutcallsDissociateOutcallScheduleHandler = outcalls.DissociateOutcallScheduleHandlerFunc(func(params outcalls.DissociateOutcallScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.DissociateOutcallSchedule has not yet been implemented")
		})
	}
	if api.ParkingLotsDissociateParkingLotExtensionHandler == nil {
		api.ParkingLotsDissociateParkingLotExtensionHandler = parking_lots.DissociateParkingLotExtensionHandlerFunc(func(params parking_lots.DissociateParkingLotExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation parking_lots.DissociateParkingLotExtension has not yet been implemented")
		})
	}
	if api.QueuesDissociateQueueExtensionHandler == nil {
		api.QueuesDissociateQueueExtensionHandler = queues.DissociateQueueExtensionHandlerFunc(func(params queues.DissociateQueueExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.DissociateQueueExtension has not yet been implemented")
		})
	}
	if api.QueuesDissociateQueueScheduleHandler == nil {
		api.QueuesDissociateQueueScheduleHandler = queues.DissociateQueueScheduleHandlerFunc(func(params queues.DissociateQueueScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.DissociateQueueSchedule has not yet been implemented")
		})
	}
	if api.TrunksDissociateTrunkEndpointCustomHandler == nil {
		api.TrunksDissociateTrunkEndpointCustomHandler = trunks.DissociateTrunkEndpointCustomHandlerFunc(func(params trunks.DissociateTrunkEndpointCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.DissociateTrunkEndpointCustom has not yet been implemented")
		})
	}
	if api.TrunksDissociateTrunkEndpointIaxHandler == nil {
		api.TrunksDissociateTrunkEndpointIaxHandler = trunks.DissociateTrunkEndpointIaxHandlerFunc(func(params trunks.DissociateTrunkEndpointIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.DissociateTrunkEndpointIax has not yet been implemented")
		})
	}
	if api.TrunksDissociateTrunkEndpointSipHandler == nil {
		api.TrunksDissociateTrunkEndpointSipHandler = trunks.DissociateTrunkEndpointSipHandlerFunc(func(params trunks.DissociateTrunkEndpointSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.DissociateTrunkEndpointSip has not yet been implemented")
		})
	}
	if api.TrunksDissociateTrunkRegisterIaxHandler == nil {
		api.TrunksDissociateTrunkRegisterIaxHandler = trunks.DissociateTrunkRegisterIaxHandlerFunc(func(params trunks.DissociateTrunkRegisterIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.DissociateTrunkRegisterIax has not yet been implemented")
		})
	}
	if api.UsersDissociateUserAgentHandler == nil {
		api.UsersDissociateUserAgentHandler = users.DissociateUserAgentHandlerFunc(func(params users.DissociateUserAgentParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.DissociateUserAgent has not yet been implemented")
		})
	}
	if api.UsersDissociateUserCallpermissionHandler == nil {
		api.UsersDissociateUserCallpermissionHandler = users.DissociateUserCallpermissionHandlerFunc(func(params users.DissociateUserCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.DissociateUserCallpermission has not yet been implemented")
		})
	}
	if api.FunckeysDissociateUserFuncKeyTemplateHandler == nil {
		api.FunckeysDissociateUserFuncKeyTemplateHandler = funckeys.DissociateUserFuncKeyTemplateHandlerFunc(func(params funckeys.DissociateUserFuncKeyTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.DissociateUserFuncKeyTemplate has not yet been implemented")
		})
	}
	if api.UsersDissociateUserLineHandler == nil {
		api.UsersDissociateUserLineHandler = users.DissociateUserLineHandlerFunc(func(params users.DissociateUserLineParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.DissociateUserLine has not yet been implemented")
		})
	}
	if api.QueuesDissociateUserQueueHandler == nil {
		api.QueuesDissociateUserQueueHandler = queues.DissociateUserQueueHandlerFunc(func(params queues.DissociateUserQueueParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.DissociateUserQueue has not yet been implemented")
		})
	}
	if api.UsersDissociateUserScheduleHandler == nil {
		api.UsersDissociateUserScheduleHandler = users.DissociateUserScheduleHandlerFunc(func(params users.DissociateUserScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.DissociateUserSchedule has not yet been implemented")
		})
	}
	if api.UsersDissociateUserVoicemailHandler == nil {
		api.UsersDissociateUserVoicemailHandler = users.DissociateUserVoicemailHandlerFunc(func(params users.DissociateUserVoicemailParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.DissociateUserVoicemail has not yet been implemented")
		})
	}
	if api.UsersExportUsersCsvHandler == nil {
		api.UsersExportUsersCsvHandler = users.ExportUsersCsvHandlerFunc(func(params users.ExportUsersCsvParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.ExportUsersCsv has not yet been implemented")
		})
	}
	if api.AccessFeaturesGetAccessFeatureHandler == nil {
		api.AccessFeaturesGetAccessFeatureHandler = access_features.GetAccessFeatureHandlerFunc(func(params access_features.GetAccessFeatureParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation access_features.GetAccessFeature has not yet been implemented")
		})
	}
	if api.AgentsGetAgentHandler == nil {
		api.AgentsGetAgentHandler = agents.GetAgentHandlerFunc(func(params agents.GetAgentParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.GetAgent has not yet been implemented")
		})
	}
	if api.ApplicationsGetApplicationHandler == nil {
		api.ApplicationsGetApplicationHandler = applications.GetApplicationHandlerFunc(func(params applications.GetApplicationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation applications.GetApplication has not yet been implemented")
		})
	}
	if api.BlocklistGetBlocklistNumberHandler == nil {
		api.BlocklistGetBlocklistNumberHandler = blocklist.GetBlocklistNumberHandlerFunc(func(params blocklist.GetBlocklistNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.GetBlocklistNumber has not yet been implemented")
		})
	}
	if api.CallfiltersGetCallFilterFallbackHandler == nil {
		api.CallfiltersGetCallFilterFallbackHandler = callfilters.GetCallFilterFallbackHandlerFunc(func(params callfilters.GetCallFilterFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.GetCallFilterFallback has not yet been implemented")
		})
	}
	if api.CallfiltersGetCallfilterHandler == nil {
		api.CallfiltersGetCallfilterHandler = callfilters.GetCallfilterHandlerFunc(func(params callfilters.GetCallfilterParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.GetCallfilter has not yet been implemented")
		})
	}
	if api.CallpermissionsGetCallpermissionHandler == nil {
		api.CallpermissionsGetCallpermissionHandler = callpermissions.GetCallpermissionHandlerFunc(func(params callpermissions.GetCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpermissions.GetCallpermission has not yet been implemented")
		})
	}
	if api.CallpickupsGetCallpickupHandler == nil {
		api.CallpickupsGetCallpickupHandler = callpickups.GetCallpickupHandlerFunc(func(params callpickups.GetCallpickupParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.GetCallpickup has not yet been implemented")
		})
	}
	if api.ConferencesGetConferenceHandler == nil {
		api.ConferencesGetConferenceHandler = conferences.GetConferenceHandlerFunc(func(params conferences.GetConferenceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation conferences.GetConference has not yet been implemented")
		})
	}
	if api.ConfigurationGetConfigurationHandler == nil {
		api.ConfigurationGetConfigurationHandler = configuration.GetConfigurationHandlerFunc(func(params configuration.GetConfigurationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation configuration.GetConfiguration has not yet been implemented")
		})
	}
	if api.ContextsGetContextHandler == nil {
		api.ContextsGetContextHandler = contexts.GetContextHandlerFunc(func(params contexts.GetContextParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation contexts.GetContext has not yet been implemented")
		})
	}
	if api.DevicesGetDeviceHandler == nil {
		api.DevicesGetDeviceHandler = devices.GetDeviceHandlerFunc(func(params devices.GetDeviceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.GetDevice has not yet been implemented")
		})
	}
	if api.LinesGetDeviceLineAssociationHandler == nil {
		api.LinesGetDeviceLineAssociationHandler = lines.GetDeviceLineAssociationHandlerFunc(func(params lines.GetDeviceLineAssociationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.GetDeviceLineAssociation has not yet been implemented")
		})
	}
	if api.DhcpGetDhcpHandler == nil {
		api.DhcpGetDhcpHandler = dhcp.GetDhcpHandlerFunc(func(params dhcp.GetDhcpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation dhcp.GetDhcp has not yet been implemented")
		})
	}
	if api.EmailsGetEmailsConfigHandler == nil {
		api.EmailsGetEmailsConfigHandler = emails.GetEmailsConfigHandlerFunc(func(params emails.GetEmailsConfigParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation emails.GetEmailsConfig has not yet been implemented")
		})
	}
	if api.EndpointsGetEndpointCustomHandler == nil {
		api.EndpointsGetEndpointCustomHandler = endpoints.GetEndpointCustomHandlerFunc(func(params endpoints.GetEndpointCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.GetEndpointCustom has not yet been implemented")
		})
	}
	if api.EndpointsGetEndpointIaxHandler == nil {
		api.EndpointsGetEndpointIaxHandler = endpoints.GetEndpointIaxHandlerFunc(func(params endpoints.GetEndpointIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.GetEndpointIax has not yet been implemented")
		})
	}
	if api.EndpointsGetEndpointSccpHandler == nil {
		api.EndpointsGetEndpointSccpHandler = endpoints.GetEndpointSccpHandlerFunc(func(params endpoints.GetEndpointSccpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.GetEndpointSccp has not yet been implemented")
		})
	}
	if api.SipGetEndpointSipHandler == nil {
		api.SipGetEndpointSipHandler = sip.GetEndpointSipHandlerFunc(func(params sip.GetEndpointSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.GetEndpointSip has not yet been implemented")
		})
	}
	if api.SipGetEndpointSipTemplateHandler == nil {
		api.SipGetEndpointSipTemplateHandler = sip.GetEndpointSipTemplateHandlerFunc(func(params sip.GetEndpointSipTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.GetEndpointSipTemplate has not yet been implemented")
		})
	}
	if api.ExtensionsGetExtensionHandler == nil {
		api.ExtensionsGetExtensionHandler = extensions.GetExtensionHandlerFunc(func(params extensions.GetExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.GetExtension has not yet been implemented")
		})
	}
	if api.ExtensionsGetExtensionFeatureHandler == nil {
		api.ExtensionsGetExtensionFeatureHandler = extensions.GetExtensionFeatureHandlerFunc(func(params extensions.GetExtensionFeatureParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.GetExtensionFeature has not yet been implemented")
		})
	}
	if api.ExternalAppsGetExternalAppHandler == nil {
		api.ExternalAppsGetExternalAppHandler = external_apps.GetExternalAppHandlerFunc(func(params external_apps.GetExternalAppParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.GetExternalApp has not yet been implemented")
		})
	}
	if api.FunckeysGetFuncKeyHandler == nil {
		api.FunckeysGetFuncKeyHandler = funckeys.GetFuncKeyHandlerFunc(func(params funckeys.GetFuncKeyParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.GetFuncKey has not yet been implemented")
		})
	}
	if api.FunckeysGetFuncKeyTemplateHandler == nil {
		api.FunckeysGetFuncKeyTemplateHandler = funckeys.GetFuncKeyTemplateHandlerFunc(func(params funckeys.GetFuncKeyTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.GetFuncKeyTemplate has not yet been implemented")
		})
	}
	if api.GroupsGetGroupHandler == nil {
		api.GroupsGetGroupHandler = groups.GetGroupHandlerFunc(func(params groups.GetGroupParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.GetGroup has not yet been implemented")
		})
	}
	if api.GroupsGetGroupFallbackHandler == nil {
		api.GroupsGetGroupFallbackHandler = groups.GetGroupFallbackHandlerFunc(func(params groups.GetGroupFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.GetGroupFallback has not yet been implemented")
		})
	}
	if api.MeetingsGetGuestMeetingHandler == nil {
		api.MeetingsGetGuestMeetingHandler = meetings.GetGuestMeetingHandlerFunc(func(params meetings.GetGuestMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.GetGuestMeeting has not yet been implemented")
		})
	}
	if api.MeetingAuthorizationsGetGuestMeetingAuthorizationHandler == nil {
		api.MeetingAuthorizationsGetGuestMeetingAuthorizationHandler = meeting_authorizations.GetGuestMeetingAuthorizationHandlerFunc(func(params meeting_authorizations.GetGuestMeetingAuthorizationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meeting_authorizations.GetGuestMeetingAuthorization has not yet been implemented")
		})
	}
	if api.HaGetHaHandler == nil {
		api.HaGetHaHandler = ha.GetHaHandlerFunc(func(params ha.GetHaParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ha.GetHa has not yet been implemented")
		})
	}
	if api.IngressesGetHTTPIngressHandler == nil {
		api.IngressesGetHTTPIngressHandler = ingresses.GetHTTPIngressHandlerFunc(func(params ingresses.GetHTTPIngressParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ingresses.GetHTTPIngress has not yet been implemented")
		})
	}
	if api.IncallsGetIncallHandler == nil {
		api.IncallsGetIncallHandler = incalls.GetIncallHandlerFunc(func(params incalls.GetIncallParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.GetIncall has not yet been implemented")
		})
	}
	if api.InfosGetInfosHandler == nil {
		api.InfosGetInfosHandler = infos.GetInfosHandlerFunc(func(params infos.GetInfosParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation infos.GetInfos has not yet been implemented")
		})
	}
	if api.IvrGetIvrHandler == nil {
		api.IvrGetIvrHandler = ivr.GetIvrHandlerFunc(func(params ivr.GetIvrParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ivr.GetIvr has not yet been implemented")
		})
	}
	if api.LinesGetLineHandler == nil {
		api.LinesGetLineHandler = lines.GetLineHandlerFunc(func(params lines.GetLineParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.GetLine has not yet been implemented")
		})
	}
	if api.LinesGetLineDeviceHandler == nil {
		api.LinesGetLineDeviceHandler = lines.GetLineDeviceHandlerFunc(func(params lines.GetLineDeviceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.GetLineDevice has not yet been implemented")
		})
	}
	if api.LocalizationGetLocalizationHandler == nil {
		api.LocalizationGetLocalizationHandler = localization.GetLocalizationHandlerFunc(func(params localization.GetLocalizationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation localization.GetLocalization has not yet been implemented")
		})
	}
	if api.MeetingsGetMeetingHandler == nil {
		api.MeetingsGetMeetingHandler = meetings.GetMeetingHandlerFunc(func(params meetings.GetMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.GetMeeting has not yet been implemented")
		})
	}
	if api.MohGetMohHandler == nil {
		api.MohGetMohHandler = moh.GetMohHandlerFunc(func(params moh.GetMohParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation moh.GetMoh has not yet been implemented")
		})
	}
	if api.MohGetMohFilesHandler == nil {
		api.MohGetMohFilesHandler = moh.GetMohFilesHandlerFunc(func(params moh.GetMohFilesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation moh.GetMohFiles has not yet been implemented")
		})
	}
	if api.OutcallsGetOutcallHandler == nil {
		api.OutcallsGetOutcallHandler = outcalls.GetOutcallHandlerFunc(func(params outcalls.GetOutcallParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.GetOutcall has not yet been implemented")
		})
	}
	if api.PagingsGetPagingHandler == nil {
		api.PagingsGetPagingHandler = pagings.GetPagingHandlerFunc(func(params pagings.GetPagingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation pagings.GetPaging has not yet been implemented")
		})
	}
	if api.ParkingLotsGetParkingLotHandler == nil {
		api.ParkingLotsGetParkingLotHandler = parking_lots.GetParkingLotHandlerFunc(func(params parking_lots.GetParkingLotParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation parking_lots.GetParkingLot has not yet been implemented")
		})
	}
	if api.PhoneNumbersGetPhoneNumberHandler == nil {
		api.PhoneNumbersGetPhoneNumberHandler = phone_numbers.GetPhoneNumberHandlerFunc(func(params phone_numbers.GetPhoneNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation phone_numbers.GetPhoneNumber has not yet been implemented")
		})
	}
	if api.PhoneNumbersGetPhoneNumberMainHandler == nil {
		api.PhoneNumbersGetPhoneNumberMainHandler = phone_numbers.GetPhoneNumberMainHandlerFunc(func(params phone_numbers.GetPhoneNumberMainParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation phone_numbers.GetPhoneNumberMain has not yet been implemented")
		})
	}
	if api.ProvisioningGetProvisioningNetworkingHandler == nil {
		api.ProvisioningGetProvisioningNetworkingHandler = provisioning.GetProvisioningNetworkingHandlerFunc(func(params provisioning.GetProvisioningNetworkingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation provisioning.GetProvisioningNetworking has not yet been implemented")
		})
	}
	if api.QueuesGetQueueHandler == nil {
		api.QueuesGetQueueHandler = queues.GetQueueHandlerFunc(func(params queues.GetQueueParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.GetQueue has not yet been implemented")
		})
	}
	if api.QueuesGetQueueFallbackHandler == nil {
		api.QueuesGetQueueFallbackHandler = queues.GetQueueFallbackHandlerFunc(func(params queues.GetQueueFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.GetQueueFallback has not yet been implemented")
		})
	}
	if api.RecordingsAnnouncementsGetRecordingsAnnouncementsHandler == nil {
		api.RecordingsAnnouncementsGetRecordingsAnnouncementsHandler = recordings_announcements.GetRecordingsAnnouncementsHandlerFunc(func(params recordings_announcements.GetRecordingsAnnouncementsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation recordings_announcements.GetRecordingsAnnouncements has not yet been implemented")
		})
	}
	if api.RegistersGetRegisterIaxHandler == nil {
		api.RegistersGetRegisterIaxHandler = registers.GetRegisterIaxHandlerFunc(func(params registers.GetRegisterIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registers.GetRegisterIax has not yet been implemented")
		})
	}
	if api.RegistrarsGetRegistrarHandler == nil {
		api.RegistrarsGetRegistrarHandler = registrars.GetRegistrarHandlerFunc(func(params registrars.GetRegistrarParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registrars.GetRegistrar has not yet been implemented")
		})
	}
	if api.RegistrarsGetRegistrarsHandler == nil {
		api.RegistrarsGetRegistrarsHandler = registrars.GetRegistrarsHandlerFunc(func(params registrars.GetRegistrarsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registrars.GetRegistrars has not yet been implemented")
		})
	}
	if api.SchedulesGetScheduleHandler == nil {
		api.SchedulesGetScheduleHandler = schedules.GetScheduleHandlerFunc(func(params schedules.GetScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation schedules.GetSchedule has not yet been implemented")
		})
	}
	if api.SipGetSipTransportHandler == nil {
		api.SipGetSipTransportHandler = sip.GetSipTransportHandlerFunc(func(params sip.GetSipTransportParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.GetSipTransport has not yet been implemented")
		})
	}
	if api.AgentsGetSkillHandler == nil {
		api.AgentsGetSkillHandler = agents.GetSkillHandlerFunc(func(params agents.GetSkillParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.GetSkill has not yet been implemented")
		})
	}
	if api.QueuesGetSkillRuleHandler == nil {
		api.QueuesGetSkillRuleHandler = queues.GetSkillRuleHandlerFunc(func(params queues.GetSkillRuleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.GetSkillRule has not yet been implemented")
		})
	}
	if api.SoundsGetSoundsHandler == nil {
		api.SoundsGetSoundsHandler = sounds.GetSoundsHandlerFunc(func(params sounds.GetSoundsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sounds.GetSounds has not yet been implemented")
		})
	}
	if api.SoundsGetSoundsFilesHandler == nil {
		api.SoundsGetSoundsFilesHandler = sounds.GetSoundsFilesHandlerFunc(func(params sounds.GetSoundsFilesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sounds.GetSoundsFiles has not yet been implemented")
		})
	}
	if api.SwitchboardsGetSwitchboardFallbackHandler == nil {
		api.SwitchboardsGetSwitchboardFallbackHandler = switchboards.GetSwitchboardFallbackHandlerFunc(func(params switchboards.GetSwitchboardFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation switchboards.GetSwitchboardFallback has not yet been implemented")
		})
	}
	if api.TenantsGetTenantHandler == nil {
		api.TenantsGetTenantHandler = tenants.GetTenantHandlerFunc(func(params tenants.GetTenantParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation tenants.GetTenant has not yet been implemented")
		})
	}
	if api.TrunksGetTrunkHandler == nil {
		api.TrunksGetTrunkHandler = trunks.GetTrunkHandlerFunc(func(params trunks.GetTrunkParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.GetTrunk has not yet been implemented")
		})
	}
	if api.UsersGetUserHandler == nil {
		api.UsersGetUserHandler = users.GetUserHandlerFunc(func(params users.GetUserParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.GetUser has not yet been implemented")
		})
	}
	if api.ExternalAppsGetUserExternalAppHandler == nil {
		api.ExternalAppsGetUserExternalAppHandler = external_apps.GetUserExternalAppHandlerFunc(func(params external_apps.GetUserExternalAppParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.GetUserExternalApp has not yet been implemented")
		})
	}
	if api.UsersGetUserFallbackHandler == nil {
		api.UsersGetUserFallbackHandler = users.GetUserFallbackHandlerFunc(func(params users.GetUserFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.GetUserFallback has not yet been implemented")
		})
	}
	if api.ForwardsGetUserForwardHandler == nil {
		api.ForwardsGetUserForwardHandler = forwards.GetUserForwardHandlerFunc(func(params forwards.GetUserForwardParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation forwards.GetUserForward has not yet been implemented")
		})
	}
	if api.FunckeysGetUserFuncKeyHandler == nil {
		api.FunckeysGetUserFuncKeyHandler = funckeys.GetUserFuncKeyHandlerFunc(func(params funckeys.GetUserFuncKeyParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.GetUserFuncKey has not yet been implemented")
		})
	}
	if api.EndpointsGetUserLineAssociatedEndpointsSipHandler == nil {
		api.EndpointsGetUserLineAssociatedEndpointsSipHandler = endpoints.GetUserLineAssociatedEndpointsSipHandlerFunc(func(params endpoints.GetUserLineAssociatedEndpointsSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.GetUserLineAssociatedEndpointsSip has not yet been implemented")
		})
	}
	if api.EndpointsGetUserLineMainAssociatedEndpointsSipHandler == nil {
		api.EndpointsGetUserLineMainAssociatedEndpointsSipHandler = endpoints.GetUserLineMainAssociatedEndpointsSipHandlerFunc(func(params endpoints.GetUserLineMainAssociatedEndpointsSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.GetUserLineMainAssociatedEndpointsSip has not yet been implemented")
		})
	}
	if api.MeetingsGetUserMeetingHandler == nil {
		api.MeetingsGetUserMeetingHandler = meetings.GetUserMeetingHandlerFunc(func(params meetings.GetUserMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.GetUserMeeting has not yet been implemented")
		})
	}
	if api.MeetingAuthorizationsGetUserMeetingAuthorizationHandler == nil {
		api.MeetingAuthorizationsGetUserMeetingAuthorizationHandler = meeting_authorizations.GetUserMeetingAuthorizationHandlerFunc(func(params meeting_authorizations.GetUserMeetingAuthorizationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meeting_authorizations.GetUserMeetingAuthorization has not yet been implemented")
		})
	}
	if api.UsersGetUserServiceHandler == nil {
		api.UsersGetUserServiceHandler = users.GetUserServiceHandlerFunc(func(params users.GetUserServiceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.GetUserService has not yet been implemented")
		})
	}
	if api.UsersGetUserServicesHandler == nil {
		api.UsersGetUserServicesHandler = users.GetUserServicesHandlerFunc(func(params users.GetUserServicesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.GetUserServices has not yet been implemented")
		})
	}
	if api.UsersGetUserVoicemailHandler == nil {
		api.UsersGetUserVoicemailHandler = users.GetUserVoicemailHandlerFunc(func(params users.GetUserVoicemailParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.GetUserVoicemail has not yet been implemented")
		})
	}
	if api.BlocklistGetUsersMeBlocklistNumberHandler == nil {
		api.BlocklistGetUsersMeBlocklistNumberHandler = blocklist.GetUsersMeBlocklistNumberHandlerFunc(func(params blocklist.GetUsersMeBlocklistNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.GetUsersMeBlocklistNumber has not yet been implemented")
		})
	}
	if api.UsersGetUsersSubscriptionsHandler == nil {
		api.UsersGetUsersSubscriptionsHandler = users.GetUsersSubscriptionsHandlerFunc(func(params users.GetUsersSubscriptionsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.GetUsersSubscriptions has not yet been implemented")
		})
	}
	if api.VoicemailsGetVoicemailHandler == nil {
		api.VoicemailsGetVoicemailHandler = voicemails.GetVoicemailHandlerFunc(func(params voicemails.GetVoicemailParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation voicemails.GetVoicemail has not yet been implemented")
		})
	}
	if api.WizardGetWizardDiscoverHandler == nil {
		api.WizardGetWizardDiscoverHandler = wizard.GetWizardDiscoverHandlerFunc(func(params wizard.GetWizardDiscoverParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation wizard.GetWizardDiscover has not yet been implemented")
		})
	}
	if api.WizardGetWizardStatusHandler == nil {
		api.WizardGetWizardStatusHandler = wizard.GetWizardStatusHandlerFunc(func(params wizard.GetWizardStatusParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation wizard.GetWizardStatus has not yet been implemented")
		})
	}
	if api.UsersHeadUserHandler == nil {
		api.UsersHeadUserHandler = users.HeadUserHandlerFunc(func(params users.HeadUserParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.HeadUser has not yet been implemented")
		})
	}
	if api.UsersImportUsersCsvHandler == nil {
		api.UsersImportUsersCsvHandler = users.ImportUsersCsvHandlerFunc(func(params users.ImportUsersCsvParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.ImportUsersCsv has not yet been implemented")
		})
	}
	if api.AccessFeaturesListAccessFeaturesHandler == nil {
		api.AccessFeaturesListAccessFeaturesHandler = access_features.ListAccessFeaturesHandlerFunc(func(params access_features.ListAccessFeaturesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation access_features.ListAccessFeatures has not yet been implemented")
		})
	}
	if api.AgentsListAgentsHandler == nil {
		api.AgentsListAgentsHandler = agents.ListAgentsHandlerFunc(func(params agents.ListAgentsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.ListAgents has not yet been implemented")
		})
	}
	if api.ApplicationsListApplicationsHandler == nil {
		api.ApplicationsListApplicationsHandler = applications.ListApplicationsHandlerFunc(func(params applications.ListApplicationsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation applications.ListApplications has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskConfbridgeWazoDefaultBridgeHandler == nil {
		api.AsteriskListAsteriskConfbridgeWazoDefaultBridgeHandler = asterisk.ListAsteriskConfbridgeWazoDefaultBridgeHandlerFunc(func(params asterisk.ListAsteriskConfbridgeWazoDefaultBridgeParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskConfbridgeWazoDefaultBridge has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskConfbridgeWazoDefaultUserHandler == nil {
		api.AsteriskListAsteriskConfbridgeWazoDefaultUserHandler = asterisk.ListAsteriskConfbridgeWazoDefaultUserHandlerFunc(func(params asterisk.ListAsteriskConfbridgeWazoDefaultUserParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskConfbridgeWazoDefaultUser has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskFeaturesApplicationmapHandler == nil {
		api.AsteriskListAsteriskFeaturesApplicationmapHandler = asterisk.ListAsteriskFeaturesApplicationmapHandlerFunc(func(params asterisk.ListAsteriskFeaturesApplicationmapParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskFeaturesApplicationmap has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskFeaturesFeaturemapHandler == nil {
		api.AsteriskListAsteriskFeaturesFeaturemapHandler = asterisk.ListAsteriskFeaturesFeaturemapHandlerFunc(func(params asterisk.ListAsteriskFeaturesFeaturemapParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskFeaturesFeaturemap has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskFeaturesGeneralHandler == nil {
		api.AsteriskListAsteriskFeaturesGeneralHandler = asterisk.ListAsteriskFeaturesGeneralHandlerFunc(func(params asterisk.ListAsteriskFeaturesGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskFeaturesGeneral has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskHepGeneralHandler == nil {
		api.AsteriskListAsteriskHepGeneralHandler = asterisk.ListAsteriskHepGeneralHandlerFunc(func(params asterisk.ListAsteriskHepGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskHepGeneral has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskIaxCallnumberlimitsHandler == nil {
		api.AsteriskListAsteriskIaxCallnumberlimitsHandler = asterisk.ListAsteriskIaxCallnumberlimitsHandlerFunc(func(params asterisk.ListAsteriskIaxCallnumberlimitsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskIaxCallnumberlimits has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskIaxGeneralHandler == nil {
		api.AsteriskListAsteriskIaxGeneralHandler = asterisk.ListAsteriskIaxGeneralHandlerFunc(func(params asterisk.ListAsteriskIaxGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskIaxGeneral has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskPjsipGlobalHandler == nil {
		api.AsteriskListAsteriskPjsipGlobalHandler = asterisk.ListAsteriskPjsipGlobalHandlerFunc(func(params asterisk.ListAsteriskPjsipGlobalParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskPjsipGlobal has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskPjsipSystemHandler == nil {
		api.AsteriskListAsteriskPjsipSystemHandler = asterisk.ListAsteriskPjsipSystemHandlerFunc(func(params asterisk.ListAsteriskPjsipSystemParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskPjsipSystem has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskQueueGeneralHandler == nil {
		api.AsteriskListAsteriskQueueGeneralHandler = asterisk.ListAsteriskQueueGeneralHandlerFunc(func(params asterisk.ListAsteriskQueueGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskQueueGeneral has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskRtpGeneralHandler == nil {
		api.AsteriskListAsteriskRtpGeneralHandler = asterisk.ListAsteriskRtpGeneralHandlerFunc(func(params asterisk.ListAsteriskRtpGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskRtpGeneral has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskRtpIceHostCandidatesHandler == nil {
		api.AsteriskListAsteriskRtpIceHostCandidatesHandler = asterisk.ListAsteriskRtpIceHostCandidatesHandlerFunc(func(params asterisk.ListAsteriskRtpIceHostCandidatesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskRtpIceHostCandidates has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskSccpGeneralHandler == nil {
		api.AsteriskListAsteriskSccpGeneralHandler = asterisk.ListAsteriskSccpGeneralHandlerFunc(func(params asterisk.ListAsteriskSccpGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskSccpGeneral has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskVoicemailGeneralHandler == nil {
		api.AsteriskListAsteriskVoicemailGeneralHandler = asterisk.ListAsteriskVoicemailGeneralHandlerFunc(func(params asterisk.ListAsteriskVoicemailGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskVoicemailGeneral has not yet been implemented")
		})
	}
	if api.AsteriskListAsteriskVoicemailZonemessagesHandler == nil {
		api.AsteriskListAsteriskVoicemailZonemessagesHandler = asterisk.ListAsteriskVoicemailZonemessagesHandlerFunc(func(params asterisk.ListAsteriskVoicemailZonemessagesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ListAsteriskVoicemailZonemessages has not yet been implemented")
		})
	}
	if api.BlocklistListBlocklistNumbersHandler == nil {
		api.BlocklistListBlocklistNumbersHandler = blocklist.ListBlocklistNumbersHandlerFunc(func(params blocklist.ListBlocklistNumbersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.ListBlocklistNumbers has not yet been implemented")
		})
	}
	if api.CallfiltersListCallFiltersHandler == nil {
		api.CallfiltersListCallFiltersHandler = callfilters.ListCallFiltersHandlerFunc(func(params callfilters.ListCallFiltersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.ListCallFilters has not yet been implemented")
		})
	}
	if api.CallpickupsListCallPickupsHandler == nil {
		api.CallpickupsListCallPickupsHandler = callpickups.ListCallPickupsHandlerFunc(func(params callpickups.ListCallPickupsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.ListCallPickups has not yet been implemented")
		})
	}
	if api.CallpermissionsListCallpermissionsHandler == nil {
		api.CallpermissionsListCallpermissionsHandler = callpermissions.ListCallpermissionsHandlerFunc(func(params callpermissions.ListCallpermissionsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpermissions.ListCallpermissions has not yet been implemented")
		})
	}
	if api.ConferencesListConferencesHandler == nil {
		api.ConferencesListConferencesHandler = conferences.ListConferencesHandlerFunc(func(params conferences.ListConferencesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation conferences.ListConferences has not yet been implemented")
		})
	}
	if api.ContextsListContextsHandler == nil {
		api.ContextsListContextsHandler = contexts.ListContextsHandlerFunc(func(params contexts.ListContextsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation contexts.ListContexts has not yet been implemented")
		})
	}
	if api.ContextsListContextsRangeHandler == nil {
		api.ContextsListContextsRangeHandler = contexts.ListContextsRangeHandlerFunc(func(params contexts.ListContextsRangeParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation contexts.ListContextsRange has not yet been implemented")
		})
	}
	if api.DevicesListDevicesHandler == nil {
		api.DevicesListDevicesHandler = devices.ListDevicesHandlerFunc(func(params devices.ListDevicesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.ListDevices has not yet been implemented")
		})
	}
	if api.EndpointsListEndpointsCustomHandler == nil {
		api.EndpointsListEndpointsCustomHandler = endpoints.ListEndpointsCustomHandlerFunc(func(params endpoints.ListEndpointsCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.ListEndpointsCustom has not yet been implemented")
		})
	}
	if api.EndpointsListEndpointsIaxHandler == nil {
		api.EndpointsListEndpointsIaxHandler = endpoints.ListEndpointsIaxHandlerFunc(func(params endpoints.ListEndpointsIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.ListEndpointsIax has not yet been implemented")
		})
	}
	if api.EndpointsListEndpointsSccpHandler == nil {
		api.EndpointsListEndpointsSccpHandler = endpoints.ListEndpointsSccpHandlerFunc(func(params endpoints.ListEndpointsSccpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.ListEndpointsSccp has not yet been implemented")
		})
	}
	if api.EndpointsListEndpointsSipHandler == nil {
		api.EndpointsListEndpointsSipHandler = endpoints.ListEndpointsSipHandlerFunc(func(params endpoints.ListEndpointsSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.ListEndpointsSip has not yet been implemented")
		})
	}
	if api.EndpointsListEndpointsSipTemplatesHandler == nil {
		api.EndpointsListEndpointsSipTemplatesHandler = endpoints.ListEndpointsSipTemplatesHandlerFunc(func(params endpoints.ListEndpointsSipTemplatesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.ListEndpointsSipTemplates has not yet been implemented")
		})
	}
	if api.ExtensionsListExtensionsHandler == nil {
		api.ExtensionsListExtensionsHandler = extensions.ListExtensionsHandlerFunc(func(params extensions.ListExtensionsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.ListExtensions has not yet been implemented")
		})
	}
	if api.ExtensionsListExtensionsFeaturesHandler == nil {
		api.ExtensionsListExtensionsFeaturesHandler = extensions.ListExtensionsFeaturesHandlerFunc(func(params extensions.ListExtensionsFeaturesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.ListExtensionsFeatures has not yet been implemented")
		})
	}
	if api.ExternalAppsListExternalAppsHandler == nil {
		api.ExternalAppsListExternalAppsHandler = external_apps.ListExternalAppsHandlerFunc(func(params external_apps.ListExternalAppsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.ListExternalApps has not yet been implemented")
		})
	}
	if api.FunckeysListFuncKeyDestinationsHandler == nil {
		api.FunckeysListFuncKeyDestinationsHandler = funckeys.ListFuncKeyDestinationsHandlerFunc(func(params funckeys.ListFuncKeyDestinationsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.ListFuncKeyDestinations has not yet been implemented")
		})
	}
	if api.FunckeysListFuncKeyTemplateHandler == nil {
		api.FunckeysListFuncKeyTemplateHandler = funckeys.ListFuncKeyTemplateHandlerFunc(func(params funckeys.ListFuncKeyTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.ListFuncKeyTemplate has not yet been implemented")
		})
	}
	if api.FunckeysListFuncKeyTemplateUserAssociationsHandler == nil {
		api.FunckeysListFuncKeyTemplateUserAssociationsHandler = funckeys.ListFuncKeyTemplateUserAssociationsHandlerFunc(func(params funckeys.ListFuncKeyTemplateUserAssociationsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.ListFuncKeyTemplateUserAssociations has not yet been implemented")
		})
	}
	if api.GroupsListGroupsHandler == nil {
		api.GroupsListGroupsHandler = groups.ListGroupsHandlerFunc(func(params groups.ListGroupsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.ListGroups has not yet been implemented")
		})
	}
	if api.IngressesListHTTPIngressesHandler == nil {
		api.IngressesListHTTPIngressesHandler = ingresses.ListHTTPIngressesHandlerFunc(func(params ingresses.ListHTTPIngressesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ingresses.ListHTTPIngresses has not yet been implemented")
		})
	}
	if api.IncallsListIncallsHandler == nil {
		api.IncallsListIncallsHandler = incalls.ListIncallsHandlerFunc(func(params incalls.ListIncallsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.ListIncalls has not yet been implemented")
		})
	}
	if api.IvrListIvrHandler == nil {
		api.IvrListIvrHandler = ivr.ListIvrHandlerFunc(func(params ivr.ListIvrParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ivr.ListIvr has not yet been implemented")
		})
	}
	if api.LinesListLinesHandler == nil {
		api.LinesListLinesHandler = lines.ListLinesHandlerFunc(func(params lines.ListLinesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.ListLines has not yet been implemented")
		})
	}
	if api.MeetingsListMeetingsHandler == nil {
		api.MeetingsListMeetingsHandler = meetings.ListMeetingsHandlerFunc(func(params meetings.ListMeetingsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.ListMeetings has not yet been implemented")
		})
	}
	if api.MohListMohHandler == nil {
		api.MohListMohHandler = moh.ListMohHandlerFunc(func(params moh.ListMohParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation moh.ListMoh has not yet been implemented")
		})
	}
	if api.OutcallsListOutcallsHandler == nil {
		api.OutcallsListOutcallsHandler = outcalls.ListOutcallsHandlerFunc(func(params outcalls.ListOutcallsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.ListOutcalls has not yet been implemented")
		})
	}
	if api.PagingsListPagingsHandler == nil {
		api.PagingsListPagingsHandler = pagings.ListPagingsHandlerFunc(func(params pagings.ListPagingsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation pagings.ListPagings has not yet been implemented")
		})
	}
	if api.ParkingLotsListParkingLotsHandler == nil {
		api.ParkingLotsListParkingLotsHandler = parking_lots.ListParkingLotsHandlerFunc(func(params parking_lots.ListParkingLotsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation parking_lots.ListParkingLots has not yet been implemented")
		})
	}
	if api.PhoneNumbersListPhoneNumbersHandler == nil {
		api.PhoneNumbersListPhoneNumbersHandler = phone_numbers.ListPhoneNumbersHandlerFunc(func(params phone_numbers.ListPhoneNumbersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation phone_numbers.ListPhoneNumbers has not yet been implemented")
		})
	}
	if api.QueuesListQueuesHandler == nil {
		api.QueuesListQueuesHandler = queues.ListQueuesHandlerFunc(func(params queues.ListQueuesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.ListQueues has not yet been implemented")
		})
	}
	if api.RegistersListRegistersIaxHandler == nil {
		api.RegistersListRegistersIaxHandler = registers.ListRegistersIaxHandlerFunc(func(params registers.ListRegistersIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registers.ListRegistersIax has not yet been implemented")
		})
	}
	if api.SchedulesListSchedulesHandler == nil {
		api.SchedulesListSchedulesHandler = schedules.ListSchedulesHandlerFunc(func(params schedules.ListSchedulesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation schedules.ListSchedules has not yet been implemented")
		})
	}
	if api.SipListSipTransportsHandler == nil {
		api.SipListSipTransportsHandler = sip.ListSipTransportsHandlerFunc(func(params sip.ListSipTransportsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.ListSipTransports has not yet been implemented")
		})
	}
	if api.QueuesListSkillRulesHandler == nil {
		api.QueuesListSkillRulesHandler = queues.ListSkillRulesHandlerFunc(func(params queues.ListSkillRulesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.ListSkillRules has not yet been implemented")
		})
	}
	if api.AgentsListSkillsHandler == nil {
		api.AgentsListSkillsHandler = agents.ListSkillsHandlerFunc(func(params agents.ListSkillsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.ListSkills has not yet been implemented")
		})
	}
	if api.SoundsListSoundsHandler == nil {
		api.SoundsListSoundsHandler = sounds.ListSoundsHandlerFunc(func(params sounds.ListSoundsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sounds.ListSounds has not yet been implemented")
		})
	}
	if api.SoundsListSoundsLanguagesHandler == nil {
		api.SoundsListSoundsLanguagesHandler = sounds.ListSoundsLanguagesHandlerFunc(func(params sounds.ListSoundsLanguagesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sounds.ListSoundsLanguages has not yet been implemented")
		})
	}
	if api.TenantsListTenantsHandler == nil {
		api.TenantsListTenantsHandler = tenants.ListTenantsHandlerFunc(func(params tenants.ListTenantsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation tenants.ListTenants has not yet been implemented")
		})
	}
	if api.TimezonesListTimezonesHandler == nil {
		api.TimezonesListTimezonesHandler = timezones.ListTimezonesHandlerFunc(func(params timezones.ListTimezonesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation timezones.ListTimezones has not yet been implemented")
		})
	}
	if api.TrunksListTrunksHandler == nil {
		api.TrunksListTrunksHandler = trunks.ListTrunksHandlerFunc(func(params trunks.ListTrunksParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.ListTrunks has not yet been implemented")
		})
	}
	if api.DevicesListUnallocatedDevicesHandler == nil {
		api.DevicesListUnallocatedDevicesHandler = devices.ListUnallocatedDevicesHandlerFunc(func(params devices.ListUnallocatedDevicesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.ListUnallocatedDevices has not yet been implemented")
		})
	}
	if api.UsersListUserHandler == nil {
		api.UsersListUserHandler = users.ListUserHandlerFunc(func(params users.ListUserParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.ListUser has not yet been implemented")
		})
	}
	if api.BlocklistListUserBlocklistNumbersHandler == nil {
		api.BlocklistListUserBlocklistNumbersHandler = blocklist.ListUserBlocklistNumbersHandlerFunc(func(params blocklist.ListUserBlocklistNumbersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.ListUserBlocklistNumbers has not yet been implemented")
		})
	}
	if api.UsersListUserCalleridOutgoingHandler == nil {
		api.UsersListUserCalleridOutgoingHandler = users.ListUserCalleridOutgoingHandlerFunc(func(params users.ListUserCalleridOutgoingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.ListUserCalleridOutgoing has not yet been implemented")
		})
	}
	if api.ExternalAppsListUserExternalAppsHandler == nil {
		api.ExternalAppsListUserExternalAppsHandler = external_apps.ListUserExternalAppsHandlerFunc(func(params external_apps.ListUserExternalAppsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.ListUserExternalApps has not yet been implemented")
		})
	}
	if api.ForwardsListUserForwardsHandler == nil {
		api.ForwardsListUserForwardsHandler = forwards.ListUserForwardsHandlerFunc(func(params forwards.ListUserForwardsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation forwards.ListUserForwards has not yet been implemented")
		})
	}
	if api.FunckeysListUserFuncKeyTemplateAssociationsHandler == nil {
		api.FunckeysListUserFuncKeyTemplateAssociationsHandler = funckeys.ListUserFuncKeyTemplateAssociationsHandlerFunc(func(params funckeys.ListUserFuncKeyTemplateAssociationsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.ListUserFuncKeyTemplateAssociations has not yet been implemented")
		})
	}
	if api.FunckeysListUserFuncKeysHandler == nil {
		api.FunckeysListUserFuncKeysHandler = funckeys.ListUserFuncKeysHandlerFunc(func(params funckeys.ListUserFuncKeysParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.ListUserFuncKeys has not yet been implemented")
		})
	}
	if api.MeetingAuthorizationsListUserMeetingAuthorizationsHandler == nil {
		api.MeetingAuthorizationsListUserMeetingAuthorizationsHandler = meeting_authorizations.ListUserMeetingAuthorizationsHandlerFunc(func(params meeting_authorizations.ListUserMeetingAuthorizationsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meeting_authorizations.ListUserMeetingAuthorizations has not yet been implemented")
		})
	}
	if api.MeetingsListUserMeetingsHandler == nil {
		api.MeetingsListUserMeetingsHandler = meetings.ListUserMeetingsHandlerFunc(func(params meetings.ListUserMeetingsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.ListUserMeetings has not yet been implemented")
		})
	}
	if api.BlocklistListUsersMeBlocklistNumbersHandler == nil {
		api.BlocklistListUsersMeBlocklistNumbersHandler = blocklist.ListUsersMeBlocklistNumbersHandlerFunc(func(params blocklist.ListUsersMeBlocklistNumbersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.ListUsersMeBlocklistNumbers has not yet been implemented")
		})
	}
	if api.VoicemailsListVoicemailsHandler == nil {
		api.VoicemailsListVoicemailsHandler = voicemails.ListVoicemailsHandlerFunc(func(params voicemails.ListVoicemailsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation voicemails.ListVoicemails has not yet been implemented")
		})
	}
	if api.BlocklistLookupUserBlocklistNumberHandler == nil {
		api.BlocklistLookupUserBlocklistNumberHandler = blocklist.LookupUserBlocklistNumberHandlerFunc(func(params blocklist.LookupUserBlocklistNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.LookupUserBlocklistNumber has not yet been implemented")
		})
	}
	if api.WizardPassWizardHandler == nil {
		api.WizardPassWizardHandler = wizard.PassWizardHandlerFunc(func(params wizard.PassWizardParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation wizard.PassWizard has not yet been implemented")
		})
	}
	if api.MeetingAuthorizationsPutUserMeetingAuthorizationAcceptHandler == nil {
		api.MeetingAuthorizationsPutUserMeetingAuthorizationAcceptHandler = meeting_authorizations.PutUserMeetingAuthorizationAcceptHandlerFunc(func(params meeting_authorizations.PutUserMeetingAuthorizationAcceptParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meeting_authorizations.PutUserMeetingAuthorizationAccept has not yet been implemented")
		})
	}
	if api.MeetingAuthorizationsPutUserMeetingAuthorizationRejectHandler == nil {
		api.MeetingAuthorizationsPutUserMeetingAuthorizationRejectHandler = meeting_authorizations.PutUserMeetingAuthorizationRejectHandlerFunc(func(params meeting_authorizations.PutUserMeetingAuthorizationRejectParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meeting_authorizations.PutUserMeetingAuthorizationReject has not yet been implemented")
		})
	}
	if api.DevicesResetDeviceAutoprovHandler == nil {
		api.DevicesResetDeviceAutoprovHandler = devices.ResetDeviceAutoprovHandlerFunc(func(params devices.ResetDeviceAutoprovParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.ResetDeviceAutoprov has not yet been implemented")
		})
	}
	if api.PhoneNumbersSetPhoneNumberMainHandler == nil {
		api.PhoneNumbersSetPhoneNumberMainHandler = phone_numbers.SetPhoneNumberMainHandlerFunc(func(params phone_numbers.SetPhoneNumberMainParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation phone_numbers.SetPhoneNumberMain has not yet been implemented")
		})
	}
	if api.AsteriskShowPjsipDocHandler == nil {
		api.AsteriskShowPjsipDocHandler = asterisk.ShowPjsipDocHandlerFunc(func(params asterisk.ShowPjsipDocParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.ShowPjsipDoc has not yet been implemented")
		})
	}
	if api.DevicesSynchronizeDeviceHandler == nil {
		api.DevicesSynchronizeDeviceHandler = devices.SynchronizeDeviceHandlerFunc(func(params devices.SynchronizeDeviceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.SynchronizeDevice has not yet been implemented")
		})
	}
	if api.AccessFeaturesUpdateAccessFeatureHandler == nil {
		api.AccessFeaturesUpdateAccessFeatureHandler = access_features.UpdateAccessFeatureHandlerFunc(func(params access_features.UpdateAccessFeatureParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation access_features.UpdateAccessFeature has not yet been implemented")
		})
	}
	if api.AgentsUpdateAgentHandler == nil {
		api.AgentsUpdateAgentHandler = agents.UpdateAgentHandlerFunc(func(params agents.UpdateAgentParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.UpdateAgent has not yet been implemented")
		})
	}
	if api.AgentsUpdateAgentQueueAssociationHandler == nil {
		api.AgentsUpdateAgentQueueAssociationHandler = agents.UpdateAgentQueueAssociationHandlerFunc(func(params agents.UpdateAgentQueueAssociationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation agents.UpdateAgentQueueAssociation has not yet been implemented")
		})
	}
	if api.ApplicationsUpdateApplicationHandler == nil {
		api.ApplicationsUpdateApplicationHandler = applications.UpdateApplicationHandlerFunc(func(params applications.UpdateApplicationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation applications.UpdateApplication has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskConfbridgeWazoDefaultBridgeHandler == nil {
		api.AsteriskUpdateAsteriskConfbridgeWazoDefaultBridgeHandler = asterisk.UpdateAsteriskConfbridgeWazoDefaultBridgeHandlerFunc(func(params asterisk.UpdateAsteriskConfbridgeWazoDefaultBridgeParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskConfbridgeWazoDefaultBridge has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskConfbridgeWazoDefaultUserHandler == nil {
		api.AsteriskUpdateAsteriskConfbridgeWazoDefaultUserHandler = asterisk.UpdateAsteriskConfbridgeWazoDefaultUserHandlerFunc(func(params asterisk.UpdateAsteriskConfbridgeWazoDefaultUserParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskConfbridgeWazoDefaultUser has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskFeaturesApplicationmapHandler == nil {
		api.AsteriskUpdateAsteriskFeaturesApplicationmapHandler = asterisk.UpdateAsteriskFeaturesApplicationmapHandlerFunc(func(params asterisk.UpdateAsteriskFeaturesApplicationmapParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskFeaturesApplicationmap has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskFeaturesFeaturemapHandler == nil {
		api.AsteriskUpdateAsteriskFeaturesFeaturemapHandler = asterisk.UpdateAsteriskFeaturesFeaturemapHandlerFunc(func(params asterisk.UpdateAsteriskFeaturesFeaturemapParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskFeaturesFeaturemap has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskFeaturesGeneralHandler == nil {
		api.AsteriskUpdateAsteriskFeaturesGeneralHandler = asterisk.UpdateAsteriskFeaturesGeneralHandlerFunc(func(params asterisk.UpdateAsteriskFeaturesGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskFeaturesGeneral has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskHepGeneralHandler == nil {
		api.AsteriskUpdateAsteriskHepGeneralHandler = asterisk.UpdateAsteriskHepGeneralHandlerFunc(func(params asterisk.UpdateAsteriskHepGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskHepGeneral has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskIaxCallnumberlimitsHandler == nil {
		api.AsteriskUpdateAsteriskIaxCallnumberlimitsHandler = asterisk.UpdateAsteriskIaxCallnumberlimitsHandlerFunc(func(params asterisk.UpdateAsteriskIaxCallnumberlimitsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskIaxCallnumberlimits has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskIaxGeneralHandler == nil {
		api.AsteriskUpdateAsteriskIaxGeneralHandler = asterisk.UpdateAsteriskIaxGeneralHandlerFunc(func(params asterisk.UpdateAsteriskIaxGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskIaxGeneral has not yet been implemented")
		})
	}
	if api.SipUpdateAsteriskPjsipGlobalHandler == nil {
		api.SipUpdateAsteriskPjsipGlobalHandler = sip.UpdateAsteriskPjsipGlobalHandlerFunc(func(params sip.UpdateAsteriskPjsipGlobalParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.UpdateAsteriskPjsipGlobal has not yet been implemented")
		})
	}
	if api.SipUpdateAsteriskPjsipSystemHandler == nil {
		api.SipUpdateAsteriskPjsipSystemHandler = sip.UpdateAsteriskPjsipSystemHandlerFunc(func(params sip.UpdateAsteriskPjsipSystemParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.UpdateAsteriskPjsipSystem has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskQueueGeneralHandler == nil {
		api.AsteriskUpdateAsteriskQueueGeneralHandler = asterisk.UpdateAsteriskQueueGeneralHandlerFunc(func(params asterisk.UpdateAsteriskQueueGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskQueueGeneral has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskRtpGeneralHandler == nil {
		api.AsteriskUpdateAsteriskRtpGeneralHandler = asterisk.UpdateAsteriskRtpGeneralHandlerFunc(func(params asterisk.UpdateAsteriskRtpGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskRtpGeneral has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskRtpIceHostCandidatesHandler == nil {
		api.AsteriskUpdateAsteriskRtpIceHostCandidatesHandler = asterisk.UpdateAsteriskRtpIceHostCandidatesHandlerFunc(func(params asterisk.UpdateAsteriskRtpIceHostCandidatesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskRtpIceHostCandidates has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskSccpGeneralHandler == nil {
		api.AsteriskUpdateAsteriskSccpGeneralHandler = asterisk.UpdateAsteriskSccpGeneralHandlerFunc(func(params asterisk.UpdateAsteriskSccpGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskSccpGeneral has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskVoicemailGeneralHandler == nil {
		api.AsteriskUpdateAsteriskVoicemailGeneralHandler = asterisk.UpdateAsteriskVoicemailGeneralHandlerFunc(func(params asterisk.UpdateAsteriskVoicemailGeneralParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskVoicemailGeneral has not yet been implemented")
		})
	}
	if api.AsteriskUpdateAsteriskVoicemailZonemessagesHandler == nil {
		api.AsteriskUpdateAsteriskVoicemailZonemessagesHandler = asterisk.UpdateAsteriskVoicemailZonemessagesHandlerFunc(func(params asterisk.UpdateAsteriskVoicemailZonemessagesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation asterisk.UpdateAsteriskVoicemailZonemessages has not yet been implemented")
		})
	}
	if api.CallfiltersUpdateCallFilterCallerUsersHandler == nil {
		api.CallfiltersUpdateCallFilterCallerUsersHandler = callfilters.UpdateCallFilterCallerUsersHandlerFunc(func(params callfilters.UpdateCallFilterCallerUsersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.UpdateCallFilterCallerUsers has not yet been implemented")
		})
	}
	if api.CallfiltersUpdateCallFilterFallbackHandler == nil {
		api.CallfiltersUpdateCallFilterFallbackHandler = callfilters.UpdateCallFilterFallbackHandlerFunc(func(params callfilters.UpdateCallFilterFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.UpdateCallFilterFallback has not yet been implemented")
		})
	}
	if api.CallfiltersUpdateCallFilterMemberUsersHandler == nil {
		api.CallfiltersUpdateCallFilterMemberUsersHandler = callfilters.UpdateCallFilterMemberUsersHandlerFunc(func(params callfilters.UpdateCallFilterMemberUsersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.UpdateCallFilterMemberUsers has not yet been implemented")
		})
	}
	if api.CallpickupsUpdateCallPickupInterceptorGroupsHandler == nil {
		api.CallpickupsUpdateCallPickupInterceptorGroupsHandler = callpickups.UpdateCallPickupInterceptorGroupsHandlerFunc(func(params callpickups.UpdateCallPickupInterceptorGroupsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.UpdateCallPickupInterceptorGroups has not yet been implemented")
		})
	}
	if api.CallpickupsUpdateCallPickupInterceptorUsersHandler == nil {
		api.CallpickupsUpdateCallPickupInterceptorUsersHandler = callpickups.UpdateCallPickupInterceptorUsersHandlerFunc(func(params callpickups.UpdateCallPickupInterceptorUsersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.UpdateCallPickupInterceptorUsers has not yet been implemented")
		})
	}
	if api.CallpickupsUpdateCallPickupTargetGroupsHandler == nil {
		api.CallpickupsUpdateCallPickupTargetGroupsHandler = callpickups.UpdateCallPickupTargetGroupsHandlerFunc(func(params callpickups.UpdateCallPickupTargetGroupsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.UpdateCallPickupTargetGroups has not yet been implemented")
		})
	}
	if api.CallpickupsUpdateCallPickupTargetUsersHandler == nil {
		api.CallpickupsUpdateCallPickupTargetUsersHandler = callpickups.UpdateCallPickupTargetUsersHandlerFunc(func(params callpickups.UpdateCallPickupTargetUsersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.UpdateCallPickupTargetUsers has not yet been implemented")
		})
	}
	if api.CallfiltersUpdateCallfilterHandler == nil {
		api.CallfiltersUpdateCallfilterHandler = callfilters.UpdateCallfilterHandlerFunc(func(params callfilters.UpdateCallfilterParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callfilters.UpdateCallfilter has not yet been implemented")
		})
	}
	if api.CallpermissionsUpdateCallpermissionHandler == nil {
		api.CallpermissionsUpdateCallpermissionHandler = callpermissions.UpdateCallpermissionHandlerFunc(func(params callpermissions.UpdateCallpermissionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpermissions.UpdateCallpermission has not yet been implemented")
		})
	}
	if api.CallpickupsUpdateCallpickupHandler == nil {
		api.CallpickupsUpdateCallpickupHandler = callpickups.UpdateCallpickupHandlerFunc(func(params callpickups.UpdateCallpickupParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation callpickups.UpdateCallpickup has not yet been implemented")
		})
	}
	if api.ConferencesUpdateConferenceHandler == nil {
		api.ConferencesUpdateConferenceHandler = conferences.UpdateConferenceHandlerFunc(func(params conferences.UpdateConferenceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation conferences.UpdateConference has not yet been implemented")
		})
	}
	if api.ConfigurationUpdateConfigurationHandler == nil {
		api.ConfigurationUpdateConfigurationHandler = configuration.UpdateConfigurationHandlerFunc(func(params configuration.UpdateConfigurationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation configuration.UpdateConfiguration has not yet been implemented")
		})
	}
	if api.ContextsUpdateContextHandler == nil {
		api.ContextsUpdateContextHandler = contexts.UpdateContextHandlerFunc(func(params contexts.UpdateContextParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation contexts.UpdateContext has not yet been implemented")
		})
	}
	if api.DevicesUpdateDeviceHandler == nil {
		api.DevicesUpdateDeviceHandler = devices.UpdateDeviceHandlerFunc(func(params devices.UpdateDeviceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation devices.UpdateDevice has not yet been implemented")
		})
	}
	if api.DhcpUpdateDhcpHandler == nil {
		api.DhcpUpdateDhcpHandler = dhcp.UpdateDhcpHandlerFunc(func(params dhcp.UpdateDhcpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation dhcp.UpdateDhcp has not yet been implemented")
		})
	}
	if api.EmailsUpdateEmailsConfigHandler == nil {
		api.EmailsUpdateEmailsConfigHandler = emails.UpdateEmailsConfigHandlerFunc(func(params emails.UpdateEmailsConfigParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation emails.UpdateEmailsConfig has not yet been implemented")
		})
	}
	if api.EndpointsUpdateEndpointCustomHandler == nil {
		api.EndpointsUpdateEndpointCustomHandler = endpoints.UpdateEndpointCustomHandlerFunc(func(params endpoints.UpdateEndpointCustomParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.UpdateEndpointCustom has not yet been implemented")
		})
	}
	if api.EndpointsUpdateEndpointIaxHandler == nil {
		api.EndpointsUpdateEndpointIaxHandler = endpoints.UpdateEndpointIaxHandlerFunc(func(params endpoints.UpdateEndpointIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.UpdateEndpointIax has not yet been implemented")
		})
	}
	if api.EndpointsUpdateEndpointSccpHandler == nil {
		api.EndpointsUpdateEndpointSccpHandler = endpoints.UpdateEndpointSccpHandlerFunc(func(params endpoints.UpdateEndpointSccpParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.UpdateEndpointSccp has not yet been implemented")
		})
	}
	if api.EndpointsUpdateEndpointSipHandler == nil {
		api.EndpointsUpdateEndpointSipHandler = endpoints.UpdateEndpointSipHandlerFunc(func(params endpoints.UpdateEndpointSipParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.UpdateEndpointSip has not yet been implemented")
		})
	}
	if api.EndpointsUpdateEndpointSipTemplateHandler == nil {
		api.EndpointsUpdateEndpointSipTemplateHandler = endpoints.UpdateEndpointSipTemplateHandlerFunc(func(params endpoints.UpdateEndpointSipTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation endpoints.UpdateEndpointSipTemplate has not yet been implemented")
		})
	}
	if api.ExtensionsUpdateExtensionHandler == nil {
		api.ExtensionsUpdateExtensionHandler = extensions.UpdateExtensionHandlerFunc(func(params extensions.UpdateExtensionParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.UpdateExtension has not yet been implemented")
		})
	}
	if api.ExtensionsUpdateExtensionFeatureHandler == nil {
		api.ExtensionsUpdateExtensionFeatureHandler = extensions.UpdateExtensionFeatureHandlerFunc(func(params extensions.UpdateExtensionFeatureParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation extensions.UpdateExtensionFeature has not yet been implemented")
		})
	}
	if api.ExternalAppsUpdateExternalAppHandler == nil {
		api.ExternalAppsUpdateExternalAppHandler = external_apps.UpdateExternalAppHandlerFunc(func(params external_apps.UpdateExternalAppParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.UpdateExternalApp has not yet been implemented")
		})
	}
	if api.FunckeysUpdateFuncKeyHandler == nil {
		api.FunckeysUpdateFuncKeyHandler = funckeys.UpdateFuncKeyHandlerFunc(func(params funckeys.UpdateFuncKeyParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.UpdateFuncKey has not yet been implemented")
		})
	}
	if api.FunckeysUpdateFuncKeyTemplateHandler == nil {
		api.FunckeysUpdateFuncKeyTemplateHandler = funckeys.UpdateFuncKeyTemplateHandlerFunc(func(params funckeys.UpdateFuncKeyTemplateParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.UpdateFuncKeyTemplate has not yet been implemented")
		})
	}
	if api.GroupsUpdateGroupHandler == nil {
		api.GroupsUpdateGroupHandler = groups.UpdateGroupHandlerFunc(func(params groups.UpdateGroupParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.UpdateGroup has not yet been implemented")
		})
	}
	if api.GroupsUpdateGroupFallbackHandler == nil {
		api.GroupsUpdateGroupFallbackHandler = groups.UpdateGroupFallbackHandlerFunc(func(params groups.UpdateGroupFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.UpdateGroupFallback has not yet been implemented")
		})
	}
	if api.GroupsUpdateGroupMemberExtensionsHandler == nil {
		api.GroupsUpdateGroupMemberExtensionsHandler = groups.UpdateGroupMemberExtensionsHandlerFunc(func(params groups.UpdateGroupMemberExtensionsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.UpdateGroupMemberExtensions has not yet been implemented")
		})
	}
	if api.GroupsUpdateGroupMemberUsersHandler == nil {
		api.GroupsUpdateGroupMemberUsersHandler = groups.UpdateGroupMemberUsersHandlerFunc(func(params groups.UpdateGroupMemberUsersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.UpdateGroupMemberUsers has not yet been implemented")
		})
	}
	if api.HaUpdateHaHandler == nil {
		api.HaUpdateHaHandler = ha.UpdateHaHandlerFunc(func(params ha.UpdateHaParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ha.UpdateHa has not yet been implemented")
		})
	}
	if api.IngressesUpdateHTTPIngressHandler == nil {
		api.IngressesUpdateHTTPIngressHandler = ingresses.UpdateHTTPIngressHandlerFunc(func(params ingresses.UpdateHTTPIngressParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ingresses.UpdateHTTPIngress has not yet been implemented")
		})
	}
	if api.IncallsUpdateIncallHandler == nil {
		api.IncallsUpdateIncallHandler = incalls.UpdateIncallHandlerFunc(func(params incalls.UpdateIncallParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation incalls.UpdateIncall has not yet been implemented")
		})
	}
	if api.IvrUpdateIvrHandler == nil {
		api.IvrUpdateIvrHandler = ivr.UpdateIvrHandlerFunc(func(params ivr.UpdateIvrParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation ivr.UpdateIvr has not yet been implemented")
		})
	}
	if api.LinesUpdateLineHandler == nil {
		api.LinesUpdateLineHandler = lines.UpdateLineHandlerFunc(func(params lines.UpdateLineParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation lines.UpdateLine has not yet been implemented")
		})
	}
	if api.LocalizationUpdateLocalizationHandler == nil {
		api.LocalizationUpdateLocalizationHandler = localization.UpdateLocalizationHandlerFunc(func(params localization.UpdateLocalizationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation localization.UpdateLocalization has not yet been implemented")
		})
	}
	if api.MeetingsUpdateMeetingHandler == nil {
		api.MeetingsUpdateMeetingHandler = meetings.UpdateMeetingHandlerFunc(func(params meetings.UpdateMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.UpdateMeeting has not yet been implemented")
		})
	}
	if api.MohUpdateMohHandler == nil {
		api.MohUpdateMohHandler = moh.UpdateMohHandlerFunc(func(params moh.UpdateMohParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation moh.UpdateMoh has not yet been implemented")
		})
	}
	if api.MohUpdateMohFilesHandler == nil {
		api.MohUpdateMohFilesHandler = moh.UpdateMohFilesHandlerFunc(func(params moh.UpdateMohFilesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation moh.UpdateMohFiles has not yet been implemented")
		})
	}
	if api.OutcallsUpdateOutcallHandler == nil {
		api.OutcallsUpdateOutcallHandler = outcalls.UpdateOutcallHandlerFunc(func(params outcalls.UpdateOutcallParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation outcalls.UpdateOutcall has not yet been implemented")
		})
	}
	if api.PagingsUpdatePagingHandler == nil {
		api.PagingsUpdatePagingHandler = pagings.UpdatePagingHandlerFunc(func(params pagings.UpdatePagingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation pagings.UpdatePaging has not yet been implemented")
		})
	}
	if api.PagingsUpdatePagingCallerUsersHandler == nil {
		api.PagingsUpdatePagingCallerUsersHandler = pagings.UpdatePagingCallerUsersHandlerFunc(func(params pagings.UpdatePagingCallerUsersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation pagings.UpdatePagingCallerUsers has not yet been implemented")
		})
	}
	if api.PagingsUpdatePagingMemberUsersHandler == nil {
		api.PagingsUpdatePagingMemberUsersHandler = pagings.UpdatePagingMemberUsersHandlerFunc(func(params pagings.UpdatePagingMemberUsersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation pagings.UpdatePagingMemberUsers has not yet been implemented")
		})
	}
	if api.ParkingLotsUpdateParkingLotHandler == nil {
		api.ParkingLotsUpdateParkingLotHandler = parking_lots.UpdateParkingLotHandlerFunc(func(params parking_lots.UpdateParkingLotParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation parking_lots.UpdateParkingLot has not yet been implemented")
		})
	}
	if api.PhoneNumbersUpdatePhoneNumbersHandler == nil {
		api.PhoneNumbersUpdatePhoneNumbersHandler = phone_numbers.UpdatePhoneNumbersHandlerFunc(func(params phone_numbers.UpdatePhoneNumbersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation phone_numbers.UpdatePhoneNumbers has not yet been implemented")
		})
	}
	if api.ProvisioningUpdateProvisioningNetworkingHandler == nil {
		api.ProvisioningUpdateProvisioningNetworkingHandler = provisioning.UpdateProvisioningNetworkingHandlerFunc(func(params provisioning.UpdateProvisioningNetworkingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation provisioning.UpdateProvisioningNetworking has not yet been implemented")
		})
	}
	if api.QueuesUpdateQueueHandler == nil {
		api.QueuesUpdateQueueHandler = queues.UpdateQueueHandlerFunc(func(params queues.UpdateQueueParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.UpdateQueue has not yet been implemented")
		})
	}
	if api.QueuesUpdateQueueFallbackHandler == nil {
		api.QueuesUpdateQueueFallbackHandler = queues.UpdateQueueFallbackHandlerFunc(func(params queues.UpdateQueueFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.UpdateQueueFallback has not yet been implemented")
		})
	}
	if api.RecordingsAnnouncementsUpdateRecordingsAnnouncementsHandler == nil {
		api.RecordingsAnnouncementsUpdateRecordingsAnnouncementsHandler = recordings_announcements.UpdateRecordingsAnnouncementsHandlerFunc(func(params recordings_announcements.UpdateRecordingsAnnouncementsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation recordings_announcements.UpdateRecordingsAnnouncements has not yet been implemented")
		})
	}
	if api.RegistersUpdateRegisterIaxHandler == nil {
		api.RegistersUpdateRegisterIaxHandler = registers.UpdateRegisterIaxHandlerFunc(func(params registers.UpdateRegisterIaxParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registers.UpdateRegisterIax has not yet been implemented")
		})
	}
	if api.RegistrarsUpdateRegistrarHandler == nil {
		api.RegistrarsUpdateRegistrarHandler = registrars.UpdateRegistrarHandlerFunc(func(params registrars.UpdateRegistrarParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation registrars.UpdateRegistrar has not yet been implemented")
		})
	}
	if api.SchedulesUpdateScheduleHandler == nil {
		api.SchedulesUpdateScheduleHandler = schedules.UpdateScheduleHandlerFunc(func(params schedules.UpdateScheduleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation schedules.UpdateSchedule has not yet been implemented")
		})
	}
	if api.SipUpdateSipTransportHandler == nil {
		api.SipUpdateSipTransportHandler = sip.UpdateSipTransportHandlerFunc(func(params sip.UpdateSipTransportParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sip.UpdateSipTransport has not yet been implemented")
		})
	}
	if api.SkillsUpdateSkillHandler == nil {
		api.SkillsUpdateSkillHandler = skills.UpdateSkillHandlerFunc(func(params skills.UpdateSkillParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation skills.UpdateSkill has not yet been implemented")
		})
	}
	if api.QueuesUpdateSkillRuleHandler == nil {
		api.QueuesUpdateSkillRuleHandler = queues.UpdateSkillRuleHandlerFunc(func(params queues.UpdateSkillRuleParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.UpdateSkillRule has not yet been implemented")
		})
	}
	if api.SoundsUpdateSoundsFilesHandler == nil {
		api.SoundsUpdateSoundsFilesHandler = sounds.UpdateSoundsFilesHandlerFunc(func(params sounds.UpdateSoundsFilesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation sounds.UpdateSoundsFiles has not yet been implemented")
		})
	}
	if api.SwitchboardsUpdateSwitchboardFallbackHandler == nil {
		api.SwitchboardsUpdateSwitchboardFallbackHandler = switchboards.UpdateSwitchboardFallbackHandlerFunc(func(params switchboards.UpdateSwitchboardFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation switchboards.UpdateSwitchboardFallback has not yet been implemented")
		})
	}
	if api.SwitchboardsUpdateSwitchboardMemberUsersHandler == nil {
		api.SwitchboardsUpdateSwitchboardMemberUsersHandler = switchboards.UpdateSwitchboardMemberUsersHandlerFunc(func(params switchboards.UpdateSwitchboardMemberUsersParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation switchboards.UpdateSwitchboardMemberUsers has not yet been implemented")
		})
	}
	if api.TrunksUpdateTrunkHandler == nil {
		api.TrunksUpdateTrunkHandler = trunks.UpdateTrunkHandlerFunc(func(params trunks.UpdateTrunkParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation trunks.UpdateTrunk has not yet been implemented")
		})
	}
	if api.UsersUpdateUserHandler == nil {
		api.UsersUpdateUserHandler = users.UpdateUserHandlerFunc(func(params users.UpdateUserParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.UpdateUser has not yet been implemented")
		})
	}
	if api.ExternalAppsUpdateUserExternalAppHandler == nil {
		api.ExternalAppsUpdateUserExternalAppHandler = external_apps.UpdateUserExternalAppHandlerFunc(func(params external_apps.UpdateUserExternalAppParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation external_apps.UpdateUserExternalApp has not yet been implemented")
		})
	}
	if api.UsersUpdateUserFallbackHandler == nil {
		api.UsersUpdateUserFallbackHandler = users.UpdateUserFallbackHandlerFunc(func(params users.UpdateUserFallbackParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.UpdateUserFallback has not yet been implemented")
		})
	}
	if api.ForwardsUpdateUserForwardHandler == nil {
		api.ForwardsUpdateUserForwardHandler = forwards.UpdateUserForwardHandlerFunc(func(params forwards.UpdateUserForwardParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation forwards.UpdateUserForward has not yet been implemented")
		})
	}
	if api.ForwardsUpdateUserForwardsHandler == nil {
		api.ForwardsUpdateUserForwardsHandler = forwards.UpdateUserForwardsHandlerFunc(func(params forwards.UpdateUserForwardsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation forwards.UpdateUserForwards has not yet been implemented")
		})
	}
	if api.FunckeysUpdateUserFuncKeyHandler == nil {
		api.FunckeysUpdateUserFuncKeyHandler = funckeys.UpdateUserFuncKeyHandlerFunc(func(params funckeys.UpdateUserFuncKeyParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.UpdateUserFuncKey has not yet been implemented")
		})
	}
	if api.FunckeysUpdateUserFuncKeysHandler == nil {
		api.FunckeysUpdateUserFuncKeysHandler = funckeys.UpdateUserFuncKeysHandlerFunc(func(params funckeys.UpdateUserFuncKeysParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation funckeys.UpdateUserFuncKeys has not yet been implemented")
		})
	}
	if api.GroupsUpdateUserGroupsHandler == nil {
		api.GroupsUpdateUserGroupsHandler = groups.UpdateUserGroupsHandlerFunc(func(params groups.UpdateUserGroupsParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation groups.UpdateUserGroups has not yet been implemented")
		})
	}
	if api.MeetingsUpdateUserMeetingHandler == nil {
		api.MeetingsUpdateUserMeetingHandler = meetings.UpdateUserMeetingHandlerFunc(func(params meetings.UpdateUserMeetingParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation meetings.UpdateUserMeeting has not yet been implemented")
		})
	}
	if api.QueuesUpdateUserQueueAssociationHandler == nil {
		api.QueuesUpdateUserQueueAssociationHandler = queues.UpdateUserQueueAssociationHandlerFunc(func(params queues.UpdateUserQueueAssociationParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation queues.UpdateUserQueueAssociation has not yet been implemented")
		})
	}
	if api.UsersUpdateUserServiceHandler == nil {
		api.UsersUpdateUserServiceHandler = users.UpdateUserServiceHandlerFunc(func(params users.UpdateUserServiceParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.UpdateUserService has not yet been implemented")
		})
	}
	if api.UsersUpdateUserServicesHandler == nil {
		api.UsersUpdateUserServicesHandler = users.UpdateUserServicesHandlerFunc(func(params users.UpdateUserServicesParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.UpdateUserServices has not yet been implemented")
		})
	}
	if api.UsersUpdateUsersCsvHandler == nil {
		api.UsersUpdateUsersCsvHandler = users.UpdateUsersCsvHandlerFunc(func(params users.UpdateUsersCsvParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation users.UpdateUsersCsv has not yet been implemented")
		})
	}
	if api.BlocklistUpdateUsersMeBlocklistNumberHandler == nil {
		api.BlocklistUpdateUsersMeBlocklistNumberHandler = blocklist.UpdateUsersMeBlocklistNumberHandlerFunc(func(params blocklist.UpdateUsersMeBlocklistNumberParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation blocklist.UpdateUsersMeBlocklistNumber has not yet been implemented")
		})
	}
	if api.VoicemailsUpdateVoicemailHandler == nil {
		api.VoicemailsUpdateVoicemailHandler = voicemails.UpdateVoicemailHandlerFunc(func(params voicemails.UpdateVoicemailParams, principal interface{}) middleware.Responder {
			return middleware.NotImplemented("operation voicemails.UpdateVoicemail has not yet been implemented")
		})
	}

	api.PreServerShutdown = func() {}

	api.ServerShutdown = func() {}

	return setupGlobalMiddleware(api.Serve(setupMiddlewares))
}

// The TLS configuration before HTTPS server starts.
func configureTLS(tlsConfig *tls.Config) {
	// Make all necessary changes to the TLS configuration here.
}

// As soon as server is initialized but not run yet, this function will be called.
// If you need to modify a config, store server instance to stop it individually later, this is the place.
// This function can be called multiple times, depending on the number of serving schemes.
// scheme value will be set accordingly: "http", "https" or "unix".
func configureServer(s *http.Server, scheme, addr string) {
}

// The middleware configuration is for the handler executors. These do not apply to the swagger.json document.
// The middleware executes after routing but before authentication, binding and validation.
func setupMiddlewares(handler http.Handler) http.Handler {
	return handler
}

// The middleware configuration happens before anything, this middleware also applies to serving the swagger.json document.
// So this is a good place to plug in a panic handling middleware, logging and metrics.
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	return handler
}
