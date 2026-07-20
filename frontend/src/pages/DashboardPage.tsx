import { useQuery } from 'react-query';
import { Monitor, Shield, AlertTriangle, Activity } from 'lucide-react';
import { reportAPI } from '../services/api';

const statsCards = [
  { label: 'Total Devices', icon: Monitor, color: 'bg-blue-500', key: 'total_devices' },
  { label: 'Active Policies', icon: Shield, color: 'bg-green-500', key: 'active_policies' },
  { label: 'Blocked URLs (24h)', icon: AlertTriangle, color: 'bg-red-500', key: 'blocked_urls' },
  { label: 'System Health', icon: Activity, color: 'bg-purple-500', key: 'health' },
];

export default function DashboardPage() {
  const { data: dashboardData } = useQuery('dashboard', () => reportAPI.dashboard());

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>
        <p className="text-gray-500">Overview of your enterprise browser security</p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {statsCards.map((card) => (
          <div key={card.key} className="card">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-500">{card.label}</p>
                <p className="text-2xl font-bold text-gray-900 mt-1">
                  {dashboardData?.data?.[card.key] || 0}
                </p>
              </div>
              <div className={`${card.color} p-3 rounded-lg`}>
                <card.icon className="w-6 h-6 text-white" />
              </div>
            </div>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="card">
          <h3 className="text-lg font-semibold text-gray-900 mb-4">Recent Events</h3>
          <div className="space-y-3">
            {dashboardData?.data?.recent_events?.map((event: any) => (
              <div key={event.id} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                <div>
                  <p className="text-sm font-medium text-gray-900">{event.event_type}</p>
                  <p className="text-xs text-gray-500">{event.hostname}</p>
                </div>
                <span className={`text-xs px-2 py-1 rounded-full ${
                  event.severity === 'high' ? 'bg-red-100 text-red-700' :
                  event.severity === 'medium' ? 'bg-yellow-100 text-yellow-700' :
                  'bg-green-100 text-green-700'
                }`}>
                  {event.severity}
                </span>
              </div>
            )) || <p className="text-gray-500 text-sm">No recent events</p>}
          </div>
        </div>

        <div className="card">
          <h3 className="text-lg font-semibold text-gray-900 mb-4">Device Status</h3>
          <div className="space-y-4">
            {Object.entries(dashboardData?.data?.device_stats || {}).map(([status, count]: [string, any]) => (
              <div key={status} className="flex items-center justify-between">
                <span className="text-sm text-gray-600 capitalize">{status}</span>
                <div className="flex items-center gap-3">
                  <div className="w-32 h-2 bg-gray-200 rounded-full overflow-hidden">
                    <div 
                      className={`h-full rounded-full ${
                        status === 'active' ? 'bg-green-500' :
                        status === 'blocked' ? 'bg-red-500' :
                        'bg-yellow-500'
                      }`}
                      style={{ width: `${Math.min((count / (dashboardData?.data?.total || 1)) * 100, 100)}%` }}
                    />
                  </div>
                  <span className="text-sm font-medium text-gray-900 w-8">{count}</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
